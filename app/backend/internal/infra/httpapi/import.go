package httpapi

import (
	"net/http"

	"meumanga/internal/usecase"
)

// maxImport limita um arquivo importado (volumes escaneados chegam a 500 MB).
const maxImport = 4 << 30

// importFile recebe um arquivo por requisição, cru no corpo. Obra, volume e
// capítulo vêm na query.
func (s *Server) importFile(w http.ResponseWriter, r *http.Request) {
	if s.deps.Importer == nil {
		writeError(w, http.StatusNotFound, "import unavailable")
		return
	}
	q := r.URL.Query()
	res, err := s.deps.Importer.Import(r.Context(), usecase.ImportRequest{
		Title: q.Get("title"), Volume: q.Get("volume"), Chapter: q.Get("chapter"),
	}, http.MaxBytesReader(w, r.Body, maxImport))
	if err != nil {
		writeUseErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
