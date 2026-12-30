package httpapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"meumanga/internal/domain"
	"meumanga/internal/infra/cookies"
	"meumanga/internal/infra/imageconv"
	"meumanga/internal/infra/session"
	"meumanga/internal/infra/updates"
	"meumanga/internal/usecase"
)

// Deps holds everything the HTTP layer serves.
type Deps struct {
	Library *usecase.Library
	// Solve abre a janela de verificação do Cloudflare e salva a sessão
	// captada. nil = recurso indisponível.
	Solve func(ctx context.Context) error
	// SolveFinish é o "Pronto, já passei": fecha a janela e lê o cookie.
	SolveFinish func()
	// Connectors liga/desliga as fontes (tela de Configurações). nil = sem tela.
	Connectors *usecase.Connectors
	Downloads  *usecase.Downloader
	Settings   *usecase.Settings
	Events     *usecase.EventBus
	// Session é o gerenciador da sessão Cloudflare (navegadores + cookie colado).
	Session SessionManager
	Host    string
	// Gate expõe o bloqueio temporário do site (rate-limit) para o /health.
	Gate *domain.RateGate
	// Quit encerra o programa (backend + frontend), liberando as portas.
	Quit func()
	// Uninstall encerra e desinstala o programa (apaga a pasta do app).
	Uninstall func()
	// Updates diz se saiu versão nova (nil = sem aviso).
	Updates func(ctx context.Context) updates.Info
	// Files acessa as páginas já baixadas (preview / apagar).
	Files FileStore
	// Editor é o "Consertar volumes": lê/edita a pasta em disco da obra (mover
	// capítulo, capa, corrigir número), sem re-scrapear o site.
	Editor *usecase.MangaEditor
	// FolderEditor é o "Consertar da pasta": mesma edição folder-first, mas sobre
	// uma pasta de mangá escolhida em qualquer lugar do disco (obra já movida).
	FolderEditor *usecase.FolderEditor
	// Mounts persiste as montagens de volumes da obra (sobrevivem a fechar o app).
	Mounts MountStore
	// UI serve o frontend embutido (SPA) em "/". Nil = só a API.
	UI http.Handler
	// Version é a versão do app (mostrada no /api/health).
	Version string
}

// SessionManager descreve, checa e ajusta a sessão Cloudflare reaproveitada.
type SessionManager interface {
	domain.SessionProvider
	Status(ctx context.Context) session.Status
	ReportUserAgent(ua string)
	SetManual(ctx context.Context, clearance, userAgent string) error
	ClearManual() error
}

// MountStore persiste as montagens de volumes (volumes montados na tela da obra).
type MountStore interface {
	SaveMount(m domain.Mount) error
	DeleteMount(source, slug string) error
	ClearMounts() (int, error)
	LoadMount(source, slug string) (domain.Mount, bool, error)
	ListMounts() ([]domain.MountSummary, error)
}

// FileStore lista, lê e apaga páginas baixadas de um capítulo.
type FileStore interface {
	ListPages(manga, volume, chapter string) ([]string, error)
	ReadPage(manga, volume, chapter, name string) ([]byte, error)
	DeletePage(manga, volume, chapter, name string) error
	// PageCount conta as páginas no disco sem criar a pasta (para verificação).
	PageCount(manga, volume, chapter string) int
}

// Server exposes the REST + SSE API.
type Server struct {
	deps Deps
	mux  *http.ServeMux
}

// New wires the routes and returns a ready http.Handler.
func New(deps Deps) *Server {
	s := &Server{deps: deps, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler returns the CORS-wrapped mux.
func (s *Server) Handler() http.Handler { return withGuard(s.mux) }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.health)
	s.mux.HandleFunc("GET /api/ping", s.ping)
	s.mux.HandleFunc("GET /api/sources", s.sources)
	s.mux.HandleFunc("GET /api/search", s.search)
	s.mux.HandleFunc("GET /api/manga/{source}/{slug}/chapters", s.chapters)
	s.mux.HandleFunc("POST /api/downloads", s.enqueue)
	s.mux.HandleFunc("GET /api/downloads", s.listJobs)
	s.mux.HandleFunc("DELETE /api/downloads", s.clearHistory)
	s.mux.HandleFunc("GET /api/downloads/{id}", s.getJob)
	s.mux.HandleFunc("DELETE /api/downloads/{id}", s.cancelJob)
	s.mux.HandleFunc("POST /api/downloads/{id}/retry", s.retryJob)
	s.mux.HandleFunc("GET /api/downloads/{id}/verify", s.verifyJob)
	s.mux.HandleFunc("POST /api/downloads/{id}/remove", s.removeJob)
	s.mux.HandleFunc("GET /api/settings", s.getSettings)
	s.mux.HandleFunc("PUT /api/settings", s.putSettings)
	s.mux.HandleFunc("POST /api/settings/pick-folder", s.pickFolder)
	s.mux.HandleFunc("GET /api/connectors", s.listConnectors)
	s.mux.HandleFunc("PUT /api/connectors", s.setAllConnectors)
	s.mux.HandleFunc("PUT /api/connectors/{id}", s.setConnector)
	s.mux.HandleFunc("GET /api/settings/pacing", s.getPacing)
	s.mux.HandleFunc("PUT /api/settings/pacing", s.putPacing)
	s.mux.HandleFunc("POST /api/quit", s.quit)
	s.mux.HandleFunc("POST /api/uninstall", s.uninstall)
	s.mux.HandleFunc("GET /api/update", s.update)
	s.mux.HandleFunc("GET /api/downloads/{id}/chapters/{idx}/pages", s.listPages)
	s.mux.HandleFunc("GET /api/downloads/{id}/chapters/{idx}/pages/{name}", s.getPage)
	s.mux.HandleFunc("DELETE /api/downloads/{id}/chapters/{idx}/pages/{name}", s.deletePage)
	// Editor "Consertar volumes" — folder-first, lê/edita a pasta em disco.
	s.mux.HandleFunc("GET /api/downloads/{id}/tree", s.getTree)
	s.mux.HandleFunc("GET /api/downloads/{id}/tree/page", s.getTreePage)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/move", s.moveChapter)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/rename", s.renameChapter)
	s.mux.HandleFunc("PUT /api/downloads/{id}/tree/cover", s.putCover)
	s.mux.HandleFunc("DELETE /api/downloads/{id}/tree/cover", s.deleteCover)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/covers/format", s.formatCovers)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/cover/revert", s.revertCover)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/page/add", s.addTreePage)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/page/delete", s.deleteTreePage)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/page/reorder", s.reorderPages)
	s.mux.HandleFunc("POST /api/downloads/{id}/tree/chapter/delete", s.deleteChapter)
	// Editor "Consertar da pasta" — mesma edição folder-first sobre uma pasta de
	// mangá escolhida em qualquer lugar do disco (endereçada por ?path=/body.path).
	s.mux.HandleFunc("POST /api/folder/pick", s.pickMangaFolder)
	s.mux.HandleFunc("GET /api/folder/library", s.folderLibrary)
	s.mux.HandleFunc("GET /api/folder/tree", s.folderTree)
	s.mux.HandleFunc("GET /api/folder/tree/page", s.folderTreePage)
	s.mux.HandleFunc("POST /api/folder/tree/move", s.folderMove)
	s.mux.HandleFunc("POST /api/folder/tree/rename", s.folderRename)
	s.mux.HandleFunc("PUT /api/folder/tree/cover", s.folderPutCover)
	s.mux.HandleFunc("DELETE /api/folder/tree/cover", s.folderDeleteCover)
	s.mux.HandleFunc("POST /api/folder/tree/covers/format", s.folderFormatCovers)
	s.mux.HandleFunc("POST /api/folder/tree/cover/revert", s.folderRevertCover)
	s.mux.HandleFunc("POST /api/folder/tree/page/add", s.folderAddPage)
	s.mux.HandleFunc("POST /api/folder/tree/page/delete", s.folderDeletePage)
	s.mux.HandleFunc("POST /api/folder/tree/page/reorder", s.folderReorderPages)
	s.mux.HandleFunc("POST /api/folder/tree/chapter/delete", s.folderDeleteChapter)
	// Montagens salvas — persistência dos volumes montados na tela da obra.
	s.mux.HandleFunc("GET /api/mounts", s.listMounts)
	s.mux.HandleFunc("DELETE /api/mounts", s.clearMounts)
	s.mux.HandleFunc("GET /api/mounts/{source}/{slug}", s.getMount)
	s.mux.HandleFunc("PUT /api/mounts/{source}/{slug}", s.saveMount)
	s.mux.HandleFunc("DELETE /api/mounts/{source}/{slug}", s.deleteMount)
	s.mux.HandleFunc("GET /api/events", s.events)
	// Sessão Cloudflare: UA do navegador que abriu o app e cookie colado à mão.
	s.mux.HandleFunc("POST /api/session/ua", s.reportUA)
	s.mux.HandleFunc("POST /api/session/manual", s.setManualSession)
	s.mux.HandleFunc("DELETE /api/session/manual", s.clearManualSession)
	s.mux.HandleFunc("POST /api/session/solve", s.solveSession)
	s.mux.HandleFunc("POST /api/session/solve/done", s.solveSessionDone)
	if s.deps.UI != nil {
		s.mux.Handle("/", s.deps.UI)
	}
}

// chapterLoc resolve (título, volume, rótulo do capítulo) de um capítulo de um job.
func (s *Server) chapterLoc(id, idxStr string) (manga, volume, chapter string, ok bool) {
	job, err := s.deps.Downloads.Get(id)
	if err != nil {
		return "", "", "", false
	}
	idx, err := strconv.Atoi(idxStr)
	if err != nil || idx < 0 || idx >= len(job.Tasks) {
		return "", "", "", false
	}
	t := job.Tasks[idx]
	return job.Title, t.Volume, "Cap " + t.Chapter.Number, true
}

func (s *Server) listPages(w http.ResponseWriter, r *http.Request) {
	manga, vol, chap, ok := s.chapterLoc(r.PathValue("id"), r.PathValue("idx"))
	if !ok {
		writeError(w, http.StatusNotFound, "chapter not found")
		return
	}
	names, err := s.deps.Files.ListPages(manga, vol, chap)
	if err != nil {
		writeError(w, http.StatusNotFound, "no pages")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pages": names})
}

func (s *Server) getPage(w http.ResponseWriter, r *http.Request) {
	manga, vol, chap, ok := s.chapterLoc(r.PathValue("id"), r.PathValue("idx"))
	if !ok {
		writeError(w, http.StatusNotFound, "chapter not found")
		return
	}
	data, err := s.deps.Files.ReadPage(manga, vol, chap, r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *Server) deletePage(w http.ResponseWriter, r *http.Request) {
	manga, vol, chap, ok := s.chapterLoc(r.PathValue("id"), r.PathValue("idx"))
	if !ok {
		writeError(w, http.StatusNotFound, "chapter not found")
		return
	}
	if err := s.deps.Files.DeletePage(manga, vol, chap, r.PathValue("name")); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	names, _ := s.deps.Files.ListPages(manga, vol, chap)
	writeJSON(w, http.StatusOK, map[string]any{"pages": names})
}

// ── Editor "Consertar volumes" (folder-first) ───────────────────────────────────

// getTree devolve a árvore em disco da obra (volumes + capítulos + páginas).
func (s *Server) getTree(w http.ResponseWriter, r *http.Request) {
	tree, err := s.deps.Editor.Tree(r.PathValue("id"))
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// getTreePage serve uma página do disco endereçada por nomes de pasta
// (?vol=&chap=&name=). vol vazio = capítulo solto (modo simples).
func (s *Server) getTreePage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	data, err := s.deps.Editor.Page(r.PathValue("id"), q.Get("vol"), q.Get("chap"), q.Get("name"))
	if err != nil {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

type moveReq struct {
	FromVolume string `json:"fromVolume"`
	ToVolume   string `json:"toVolume"`
	Chapter    string `json:"chapter"` // nome da pasta, ex.: "Cap 5"
}

// moveChapter move a pasta de um capítulo entre volumes.
func (s *Server) moveChapter(w http.ResponseWriter, r *http.Request) {
	var req moveReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.Editor.Move(r.PathValue("id"), req.FromVolume, req.ToVolume, req.Chapter)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type renameReq struct {
	Volume    string `json:"volume"` // nome da subpasta do volume ("" = modo simples)
	OldNumber string `json:"oldNumber"`
	NewNumber string `json:"newNumber"`
}

// renameChapter corrige o número de um capítulo (renomeia "Cap N").
func (s *Server) renameChapter(w http.ResponseWriter, r *http.Request) {
	var req renameReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OldNumber == "" || req.NewNumber == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.Editor.Rename(r.PathValue("id"), req.Volume, req.OldNumber, req.NewNumber)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type coverReq struct {
	Volume      string `json:"volume"`
	Chapter     string `json:"chapter"` // pasta do capítulo ("" = capa do volume, 1º capítulo)
	Image       string `json:"image"`   // data URL (qualquer formato); convertido para JPEG
	Mode        string `json:"mode"`    // "insert" (adicionar, empurra páginas) | "replace" (trocar)
	Width       int    `json:"width"`   // redimensiona para width×height; 0 = mantém original
	Height      int    `json:"height"`
	FormatKind  string `json:"formatKind"`  // "original" | "kindle" | "custom" (para persistir)
	FormatLabel string `json:"formatLabel"` // rótulo amigável do formato aplicado
}

// putCover adiciona ou troca a 001.jpg do alvo: sem chapter é a capa do volume
// (1º capítulo); com chapter é a 1ª página só daquele capítulo.
func (s *Server) putCover(w http.ResponseWriter, r *http.Request) {
	var req coverReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Image == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	jpeg, err := decodeCover(req.Image, req.Width, req.Height)
	if err != nil || len(jpeg) == 0 {
		writeError(w, http.StatusBadRequest, "invalid image")
		return
	}
	tree, err := s.deps.Editor.SetCover(r.PathValue("id"), req.Volume, req.Chapter, jpeg, req.Mode != "replace", req.FormatKind, req.FormatLabel, req.Width, req.Height)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// addTreePage acrescenta uma imagem como nova última página do capítulo (o Mode
// de coverReq é ignorado; aqui sempre é acréscimo no fim).
func (s *Server) addTreePage(w http.ResponseWriter, r *http.Request) {
	var req coverReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" || req.Image == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	jpeg, err := decodeCover(req.Image, req.Width, req.Height)
	if err != nil || len(jpeg) == 0 {
		writeError(w, http.StatusBadRequest, "invalid image")
		return
	}
	tree, err := s.deps.Editor.AddPage(r.PathValue("id"), req.Volume, req.Chapter, jpeg)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type formatReq struct {
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Volume      string `json:"volume"`      // preenchido junto de Chapter = capa de UM capítulo
	Chapter     string `json:"chapter"`     // "" = redimensiona a capa de TODOS os volumes
	FormatKind  string `json:"formatKind"`  // "kindle" | "custom" (para persistir)
	FormatLabel string `json:"formatLabel"` // rótulo amigável do formato aplicado
}

// formatCovers redimensiona capas para width×height: com Chapter, só a capa
// daquele capítulo; sem Chapter, a capa (1ª pág. do 1º cap.) de TODOS os volumes.
func (s *Server) formatCovers(w http.ResponseWriter, r *http.Request) {
	var req formatReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Width <= 0 || req.Height <= 0 {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	id := r.PathValue("id")
	var tree domain.MangaTree
	var err error
	if req.Chapter != "" {
		tree, err = s.deps.Editor.FormatCover(id, req.Volume, req.Chapter, req.FormatKind, req.FormatLabel, req.Width, req.Height)
	} else {
		tree, err = s.deps.Editor.FormatCovers(id, req.FormatKind, req.FormatLabel, req.Width, req.Height)
	}
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type revertReq struct {
	Volume  string `json:"volume"`
	Chapter string `json:"chapter"`
}

// revertCover volta a capa de um capítulo ao original guardado no SQLite.
func (s *Server) revertCover(w http.ResponseWriter, r *http.Request) {
	var req revertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.Editor.RevertCover(r.PathValue("id"), req.Volume, req.Chapter)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type pageOpReq struct {
	Volume  string   `json:"volume"`  // subpasta do volume ("" = capítulo solto)
	Chapter string   `json:"chapter"` // nome da pasta, ex.: "Cap 5"
	Name    string   `json:"name"`    // arquivo da página, ex.: "003.jpg" (delete)
	Order   []string `json:"order"`   // nova ordem dos arquivos (reorder)
}

// deleteTreePage apaga uma página específica de um capítulo e renumera o resto.
func (s *Server) deleteTreePage(w http.ResponseWriter, r *http.Request) {
	var req pageOpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.Editor.DeletePage(r.PathValue("id"), req.Volume, req.Chapter, req.Name)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// reorderPages reordena as páginas de um capítulo (nova sequência em `order`).
func (s *Server) reorderPages(w http.ResponseWriter, r *http.Request) {
	var req pageOpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" || len(req.Order) == 0 {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.Editor.ReorderPages(r.PathValue("id"), req.Volume, req.Chapter, req.Order)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type chapterOpReq struct {
	Volume  string `json:"volume"`  // subpasta do volume ("" = capítulo solto)
	Chapter string `json:"chapter"` // nome da pasta, ex.: "Cap 5"
}

// deleteChapter apaga a pasta inteira de um capítulo (não renumera os irmãos).
func (s *Server) deleteChapter(w http.ResponseWriter, r *http.Request) {
	var req chapterOpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.Editor.DeleteChapter(r.PathValue("id"), req.Volume, req.Chapter)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// deleteCover remove a 1ª página do alvo (?vol=&chap=). Sem chap = capa do
// volume (1º capítulo); com chap = 1ª página só daquele capítulo.
func (s *Server) deleteCover(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tree, err := s.deps.Editor.RemoveCover(r.PathValue("id"), q.Get("vol"), q.Get("chap"))
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// ── Editor "Consertar da pasta" (folder-first, pasta arbitrária no disco) ────────

// pickMangaFolder abre o seletor nativo e devolve o caminho escolhido ("" se
// cancelado), sem alterar nenhuma preferência.
func (s *Server) pickMangaFolder(w http.ResponseWriter, r *http.Request) {
	dir, err := s.deps.Settings.PickFolder(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": dir})
}

// folderLibrary varre a pasta central (a mesma dos downloads) e devolve o resumo
// de cada obra — a biblioteca de "Meus Mangas". Sem parâmetros: a raiz é sempre
// a pasta de downloads (biblioteca e destino unificados).
func (s *Server) folderLibrary(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.FolderEditor.Library(s.deps.Settings.DownloadDir())
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// folderTree varre a pasta escolhida (?path=) e devolve os volumes/capítulos.
func (s *Server) folderTree(w http.ResponseWriter, r *http.Request) {
	tree, err := s.deps.FolderEditor.Tree(r.URL.Query().Get("path"))
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// folderTreePage serve uma página do disco endereçada por (?path=&vol=&chap=&name=).
func (s *Server) folderTreePage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	data, err := s.deps.FolderEditor.Page(q.Get("path"), q.Get("vol"), q.Get("chap"), q.Get("name"))
	if err != nil {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

type folderMoveReq struct {
	Path       string `json:"path"`
	FromVolume string `json:"fromVolume"`
	ToVolume   string `json:"toVolume"`
	Chapter    string `json:"chapter"`
}

func (s *Server) folderMove(w http.ResponseWriter, r *http.Request) {
	var req folderMoveReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.FolderEditor.Move(req.Path, req.FromVolume, req.ToVolume, req.Chapter)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type folderRenameReq struct {
	Path      string `json:"path"`
	Volume    string `json:"volume"`
	OldNumber string `json:"oldNumber"`
	NewNumber string `json:"newNumber"`
}

func (s *Server) folderRename(w http.ResponseWriter, r *http.Request) {
	var req folderRenameReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OldNumber == "" || req.NewNumber == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.FolderEditor.Rename(req.Path, req.Volume, req.OldNumber, req.NewNumber)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type folderCoverReq struct {
	Path        string `json:"path"`
	Volume      string `json:"volume"`
	Chapter     string `json:"chapter"` // pasta do capítulo ("" = capa do volume, 1º capítulo)
	Image       string `json:"image"`
	Mode        string `json:"mode"`
	Width       int    `json:"width"` // redimensiona para width×height; 0 = mantém original
	Height      int    `json:"height"`
	FormatKind  string `json:"formatKind"`
	FormatLabel string `json:"formatLabel"`
}

func (s *Server) folderPutCover(w http.ResponseWriter, r *http.Request) {
	var req folderCoverReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Image == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	jpeg, err := decodeCover(req.Image, req.Width, req.Height)
	if err != nil || len(jpeg) == 0 {
		writeError(w, http.StatusBadRequest, "invalid image")
		return
	}
	tree, err := s.deps.FolderEditor.SetCover(req.Path, req.Volume, req.Chapter, jpeg, req.Mode != "replace", req.FormatKind, req.FormatLabel, req.Width, req.Height)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// folderAddPage acrescenta uma imagem como nova última página do capítulo.
func (s *Server) folderAddPage(w http.ResponseWriter, r *http.Request) {
	var req folderCoverReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" || req.Image == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	jpeg, err := decodeCover(req.Image, req.Width, req.Height)
	if err != nil || len(jpeg) == 0 {
		writeError(w, http.StatusBadRequest, "invalid image")
		return
	}
	tree, err := s.deps.FolderEditor.AddPage(req.Path, req.Volume, req.Chapter, jpeg)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type folderFormatReq struct {
	Path        string `json:"path"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Volume      string `json:"volume"`  // preenchido junto de Chapter = capa de UM capítulo
	Chapter     string `json:"chapter"` // "" = redimensiona a capa de TODOS os volumes
	FormatKind  string `json:"formatKind"`
	FormatLabel string `json:"formatLabel"`
}

// folderFormatCovers redimensiona capas na pasta escolhida: com Chapter, só a
// capa daquele capítulo; sem Chapter, a de TODOS os volumes.
func (s *Server) folderFormatCovers(w http.ResponseWriter, r *http.Request) {
	var req folderFormatReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Width <= 0 || req.Height <= 0 {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	var tree domain.MangaTree
	var err error
	if req.Chapter != "" {
		tree, err = s.deps.FolderEditor.FormatCover(req.Path, req.Volume, req.Chapter, req.FormatKind, req.FormatLabel, req.Width, req.Height)
	} else {
		tree, err = s.deps.FolderEditor.FormatCovers(req.Path, req.FormatKind, req.FormatLabel, req.Width, req.Height)
	}
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type folderRevertReq struct {
	Path    string `json:"path"`
	Volume  string `json:"volume"`
	Chapter string `json:"chapter"`
}

// folderRevertCover volta a capa de um capítulo ao original guardado.
func (s *Server) folderRevertCover(w http.ResponseWriter, r *http.Request) {
	var req folderRevertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.FolderEditor.RevertCover(req.Path, req.Volume, req.Chapter)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

func (s *Server) folderDeleteCover(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tree, err := s.deps.FolderEditor.RemoveCover(q.Get("path"), q.Get("vol"), q.Get("chap"))
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type folderPageOpReq struct {
	Path    string   `json:"path"`
	Volume  string   `json:"volume"`
	Chapter string   `json:"chapter"`
	Name    string   `json:"name"`
	Order   []string `json:"order"`
}

func (s *Server) folderDeletePage(w http.ResponseWriter, r *http.Request) {
	var req folderPageOpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.FolderEditor.DeletePage(req.Path, req.Volume, req.Chapter, req.Name)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

func (s *Server) folderReorderPages(w http.ResponseWriter, r *http.Request) {
	var req folderPageOpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" || len(req.Order) == 0 {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.FolderEditor.ReorderPages(req.Path, req.Volume, req.Chapter, req.Order)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type folderChapterOpReq struct {
	Path    string `json:"path"`
	Volume  string `json:"volume"`
	Chapter string `json:"chapter"`
}

func (s *Server) folderDeleteChapter(w http.ResponseWriter, r *http.Request) {
	var req folderChapterOpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Chapter == "" {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	tree, err := s.deps.FolderEditor.DeleteChapter(req.Path, req.Volume, req.Chapter)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// ── Montagens salvas (persistência dos volumes montados) ─────────────────────────

// listMounts devolve o resumo de todas as montagens salvas (sem as capas).
func (s *Server) listMounts(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Mounts.ListMounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// getMount devolve a montagem completa de uma obra (com as capas), ou 404.
func (s *Server) getMount(w http.ResponseWriter, r *http.Request) {
	m, ok, err := s.deps.Mounts.LoadMount(r.PathValue("source"), r.PathValue("slug"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "mount not found")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

type saveMountReq struct {
	Title    string               `json:"title"`
	ThumbURL string               `json:"thumbUrl"`
	Volumes  []domain.MountVolume `json:"volumes"`
	// Baseline é o que o Volume Inteligente montou (para o reset "desfazer
	// edições manuais"). Vazio quando a montagem é manual.
	Baseline []domain.MountVolume `json:"baseline,omitempty"`
}

// saveMount grava (ou substitui) a montagem de uma obra.
func (s *Server) saveMount(w http.ResponseWriter, r *http.Request) {
	var req saveMountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	m := domain.Mount{
		Source:    r.PathValue("source"),
		Slug:      r.PathValue("slug"),
		Title:     req.Title,
		ThumbURL:  req.ThumbURL,
		UpdatedAt: time.Now(),
		Volumes:   req.Volumes,
		Baseline:  req.Baseline,
	}
	if err := s.deps.Mounts.SaveMount(m); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// deleteMount remove a montagem de uma obra.
func (s *Server) deleteMount(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Mounts.DeleteMount(r.PathValue("source"), r.PathValue("slug")); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// clearMounts apaga todas as montagens salvas de uma vez.
func (s *Server) clearMounts(w http.ResponseWriter, r *http.Request) {
	removed, err := s.deps.Mounts.ClearMounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"removed": removed})
}

// quit encerra o programa após responder (o frontend usa isto no "Encerrar").
func (s *Server) quit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "encerrando"})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	if s.deps.Quit != nil {
		s.deps.Quit()
	}
}

// uninstall encerra e desinstala após responder (Configurações → Desinstalar).
// Os mangás baixados ficam: só a pasta do app (programa, banco, log, sessão) sai.
func (s *Server) uninstall(w http.ResponseWriter, r *http.Request) {
	if s.deps.Uninstall == nil {
		writeError(w, http.StatusNotImplemented, "desinstalar não está disponível")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "desinstalando"})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	s.deps.Uninstall()
}

// update devolve a versão rodando e, se houver, a última release (aviso de
// versão nova e link para baixar).
func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	if s.deps.Updates == nil {
		writeJSON(w, http.StatusOK, updates.Info{Current: s.deps.Version, URL: updates.ReleasesURL})
		return
	}
	writeJSON(w, http.StatusOK, s.deps.Updates(r.Context()))
}

// ping é a checagem barata (sem tocar no site) usada para detectar uma instância
// do app já rodando.
func (s *Server) ping(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"app": "meu-manga", "version": s.deps.Version})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	st := s.deps.Session.Status(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"app":     "meu-manga",
		"version": s.deps.Version,
		"session": map[string]any{
			"valid":   st.Valid,
			"source":  s.deps.Host,
			"reason":  string(st.Reason),
			"browser": st.Browser,
			"manual":  st.Manual,
			"detail":  sessionDetail(st, s.deps.Host),
		},
		"block": s.blockStatus(),
	})
}

// sessionDetail explica em pt-BR o estado da sessão (mostrado no aviso da UI).
func sessionDetail(st session.Status, host string) string {
	in := ""
	if st.Browser != "" && st.Browser != "manual" {
		in = " (" + st.Browser + ")"
	}
	const tip = ` Clique em "Passar a verificação".`
	switch st.Reason {
	case cookies.ReasonOK:
		return "sessão ok"
	case cookies.ReasonExpired:
		return "A verificação do navegador" + in + " venceu." + tip
	case cookies.ReasonAppBound:
		return "O " + st.Browser + " no Windows não deixa outros programas lerem a verificação." + tip
	case cookies.ReasonLocked:
		return "O " + st.Browser + " está aberto e segurando o arquivo da verificação." + tip
	case cookies.ReasonNoKey, cookies.ReasonDecrypt:
		return "Não consegui ler a verificação do " + st.Browser + "." + tip
	case cookies.ReasonRejected:
		return "Achei uma verificação no navegador" + in + ", mas o site não aceitou mais." + tip
	case cookies.ReasonManualBad:
		return "O cookie colado não vale mais. Cole um novo ou remova para voltar ao normal."
	}
	return "Passe o desafio de " + host + " uma vez para continuar."
}

func (s *Server) reportUA(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserAgent string `json:"userAgent"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	s.deps.Session.ReportUserAgent(body.UserAgent)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) setManualSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Clearance string `json:"cfClearance"`
		UserAgent string `json:"userAgent"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.deps.Session.SetManual(r.Context(), body.Clearance, body.UserAgent); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.health(w, r)
}

// solveSession abre a janela de verificação e só responde quando o desafio
// for passado (ou a janela fechada / o prazo acabar). Devolve o /health novo.
func (s *Server) solveSession(w http.ResponseWriter, r *http.Request) {
	if s.deps.Solve == nil {
		writeError(w, http.StatusNotFound, "verificação pelo app indisponível")
		return
	}
	if err := s.deps.Solve(r.Context()); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.health(w, r)
}

func (s *Server) solveSessionDone(w http.ResponseWriter, r *http.Request) {
	if s.deps.SolveFinish != nil {
		s.deps.SolveFinish()
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) clearManualSession(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Session.ClearManual(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// blockStatus descreve o bloqueio temporário ativo (rate-limit do site), ou nil.
// É distinto da sessão Cloudflare: aqui não há desafio a resolver, só esperar.
func (s *Server) blockStatus() any {
	if s.deps.Gate == nil {
		return nil
	}
	be := s.deps.Gate.Blocked(time.Now())
	if be == nil {
		return nil
	}
	return map[string]any{
		"active":  true,
		"until":   be.Until.Format(time.RFC3339),
		"rawTime": be.RawTime,
		"message": be.Error(),
	}
}

func (s *Server) sources(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.deps.Library.Sources())
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	source := def(r.URL.Query().Get("source"), "sakura")
	query := r.URL.Query().Get("q")
	if query == "" {
		writeError(w, http.StatusBadRequest, "missing q")
		return
	}
	res, err := s.deps.Library.Search(r.Context(), source, query)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) chapters(w http.ResponseWriter, r *http.Request) {
	source := r.PathValue("source")
	slug := r.PathValue("slug")
	res, err := s.deps.Library.Chapters(r.Context(), source, slug)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type volumeDTO struct {
	Name       string           `json:"name"`
	CoverImage string           `json:"coverImage"`
	Chapters   []domain.Chapter `json:"chapters"`
}

type enqueueReq struct {
	Source   string           `json:"source"`
	Slug     string           `json:"slug"`
	Title    string           `json:"title"`
	Order    string           `json:"order"`
	Chapters []domain.Chapter `json:"chapters"`
	Volumes  []volumeDTO      `json:"volumes"`
}

func (s *Server) enqueue(w http.ResponseWriter, r *http.Request) {
	var req enqueueReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	dr := usecase.DownloadRequest{Source: req.Source, Slug: req.Slug, Title: req.Title, Order: req.Order}

	if len(req.Volumes) > 0 {
		for _, v := range req.Volumes {
			if len(v.Chapters) == 0 {
				continue
			}
			cover, err := decodeCover(v.CoverImage, 0, 0)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid cover for "+v.Name)
				return
			}
			dr.Volumes = append(dr.Volumes, usecase.VolumeReq{Name: v.Name, Cover: cover, Chapters: v.Chapters})
		}
	} else if len(req.Chapters) > 0 {
		// modo simples: um volume sem nome (sem subpasta de volume)
		dr.Volumes = []usecase.VolumeReq{{Chapters: req.Chapters}}
	}

	if len(dr.Volumes) == 0 {
		writeError(w, http.StatusBadRequest, "no chapters")
		return
	}
	id, err := s.deps.Downloads.Enqueue(dr)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"jobId": id})
}

// decodeCover decodifica um data URL de imagem e converte para JPEG,
// opcionalmente redimensionando para width×height (0 = mantém o tamanho original).
func decodeCover(dataURL string, width, height int) ([]byte, error) {
	if dataURL == "" {
		return nil, nil
	}
	raw := dataURL
	if _, after, found := strings.Cut(dataURL, "base64,"); found {
		raw = after
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, err
	}
	return imageconv.ToJPEGSized(decoded, width, height)
}

func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.deps.Downloads.List())
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.deps.Downloads.Get(r.PathValue("id"))
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Server) cancelJob(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Downloads.Cancel(r.PathValue("id")); err != nil {
		writeUseErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// clearHistory remove de uma vez todos os jobs já finalizados do histórico.
func (s *Server) clearHistory(w http.ResponseWriter, r *http.Request) {
	removed := s.deps.Downloads.ClearHistory()
	writeJSON(w, http.StatusOK, map[string]int{"removed": removed})
}

// retryJob refaz os capítulos que faltaram NO MESMO job (não cria outro). Filtros
// opcionais via query: ?volume=<nome> refaz só um volume; ?chapter=<id> refaz só
// um capítulo; ?force=1 inclui capítulos já concluídos (para re-baixar arquivos
// que sumiram da pasta). Sem filtro, refaz todos os não-concluídos.
func (s *Server) retryJob(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := usecase.RetryFilter{
		ByVolume:         q.Has("volume"),
		Volume:           q.Get("volume"),
		ChapterID:        q.Get("chapter"),
		IncludeCompleted: q.Get("force") == "1",
	}
	id, err := s.deps.Downloads.Retry(r.PathValue("id"), filter)
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"jobId": id})
}

// verifyJob confere, na PASTA REAL escolhida pelo usuário, quantas páginas cada
// capítulo tem de fato. O histórico (SQLite) pode dizer "baixado", mas os
// arquivos podem ter sido movidos/apagados (ex.: transferidos para um SSD
// externo) — aqui devolvemos a verdade do disco para a UI destacar a diferença.
func (s *Server) verifyJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.deps.Downloads.Get(r.PathValue("id"))
	if err != nil {
		writeUseErr(w, err)
		return
	}
	type taskDisk struct {
		ChapterID string `json:"chapterId"`
		Pages     int    `json:"pages"`
		OnDisk    bool   `json:"onDisk"`
	}
	tasks := make([]taskDisk, 0, len(job.Tasks))
	for _, t := range job.Tasks {
		n := s.deps.Files.PageCount(job.Title, t.Volume, "Cap "+t.Chapter.Number)
		tasks = append(tasks, taskDisk{ChapterID: t.Chapter.ID, Pages: n, OnDisk: n > 0})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"root":  s.deps.Settings.DownloadDir(),
		"tasks": tasks,
	})
}

// removeJob apaga um job do histórico (cancela antes, se estiver rodando).
func (s *Server) removeJob(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Downloads.Remove(r.PathValue("id")); err != nil {
		writeUseErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// settingsPayload monta o JSON completo de configurações (pasta + formato do
// nome dos volumes + última pasta aberta), tudo persistido no SQLite.
func (s *Server) settingsPayload() map[string]any {
	f := s.deps.Settings.VolumeFormat()
	return map[string]any{
		"downloadDir":       s.deps.Settings.DownloadDir(),
		"downloadDirExists": s.deps.Settings.DownloadDirAvailable(),
		"mangaFolder":       s.deps.Settings.MangaFolder(),
		"volumeNameFormat": map[string]any{
			"prefix": f.Prefix,
			"digits": f.Digits,
		},
	}
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.settingsPayload())
}

type volumeFormatDTO struct {
	Prefix string `json:"prefix"`
	Digits int    `json:"digits"`
}

// settingsReq: campos opcionais (ponteiros) — atualiza só o que vier no corpo.
type settingsReq struct {
	DownloadDir      *string          `json:"downloadDir"`
	MangaFolder      *string          `json:"mangaFolder"`
	VolumeNameFormat *volumeFormatDTO `json:"volumeNameFormat"`
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var req settingsReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.DownloadDir != nil {
		if *req.DownloadDir == "" {
			writeError(w, http.StatusBadRequest, "invalid downloadDir")
			return
		}
		if err := s.deps.Settings.SetDownloadDir(*req.DownloadDir); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if req.MangaFolder != nil {
		if err := s.deps.Settings.SetMangaFolder(*req.MangaFolder); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if req.VolumeNameFormat != nil {
		if err := s.deps.Settings.SetVolumeFormat(usecase.VolumeFormat{
			Prefix: req.VolumeNameFormat.Prefix,
			Digits: req.VolumeNameFormat.Digits,
		}); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, s.settingsPayload())
}

type connectorReq struct {
	Enabled *bool `json:"enabled"`
}

func decodeConnectorReq(w http.ResponseWriter, r *http.Request) (bool, bool) {
	var req connectorReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Enabled == nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return false, false
	}
	return *req.Enabled, true
}

func (s *Server) listConnectors(w http.ResponseWriter, r *http.Request) {
	if s.deps.Connectors == nil {
		writeJSON(w, http.StatusOK, []usecase.ConnectorInfo{})
		return
	}
	writeJSON(w, http.StatusOK, s.deps.Connectors.All())
}

func (s *Server) setConnector(w http.ResponseWriter, r *http.Request) {
	on, ok := decodeConnectorReq(w, r)
	if !ok {
		return
	}
	if s.deps.Connectors == nil {
		writeError(w, http.StatusNotFound, "connectors unavailable")
		return
	}
	if err := s.deps.Connectors.SetEnabled(r.PathValue("id"), on); err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.deps.Connectors.All())
}

func (s *Server) setAllConnectors(w http.ResponseWriter, r *http.Request) {
	on, ok := decodeConnectorReq(w, r)
	if !ok {
		return
	}
	if s.deps.Connectors == nil {
		writeError(w, http.StatusNotFound, "connectors unavailable")
		return
	}
	if err := s.deps.Connectors.SetAll(on); err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.deps.Connectors.All())
}

func (s *Server) getPacing(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.deps.Settings.Pacing())
}

type pacingReq struct {
	ChapterDelayMs int64 `json:"chapterDelayMs"`
	BatchSize      int   `json:"batchSize"`
	BatchPauseMs   int64 `json:"batchPauseMs"`
}

func (s *Server) putPacing(w http.ResponseWriter, r *http.Request) {
	var req pacingReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.deps.Settings.SetPacing(req.ChapterDelayMs, req.BatchSize, req.BatchPauseMs); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.deps.Settings.Pacing())
}

func (s *Server) pickFolder(w http.ResponseWriter, r *http.Request) {
	if _, err := s.deps.Settings.PickDownloadDir(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.settingsPayload())
}

func writeUseErr(w http.ResponseWriter, err error) {
	// bloqueio temporário do site (atividade incomum): 503, distinto do 424 do CF
	if _, ok := domain.AsBlocked(err); ok {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	switch {
	case errors.Is(err, domain.ErrSourceNotFound),
		errors.Is(err, domain.ErrJobNotFound),
		errors.Is(err, domain.ErrNoCover),
		errors.Is(err, os.ErrNotExist),
		errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrNothingToRetry),
		errors.Is(err, domain.ErrSourceDisabled),
		errors.Is(err, domain.ErrEditBusy),
		errors.Is(err, domain.ErrChapterExists):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrBadOrder):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrNoSession):
		writeError(w, http.StatusFailedDependency, err.Error())
	default:
		writeError(w, http.StatusBadGateway, err.Error())
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func def(v, d string) string {
	if v == "" {
		return d
	}
	return v
}
