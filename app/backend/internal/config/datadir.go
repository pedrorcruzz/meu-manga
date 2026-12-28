package config

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// MigrateDataDir move os dados da pasta antiga (~/.meumanga) para a nova, uma
// única vez: só quando a antiga existe e a nova ainda não. Tenta renomear
// (instantâneo); se não der (outro disco), copia tudo e só então apaga a
// antiga. Devolve true se migrou.
func MigrateDataDir(oldDir, newDir string) (bool, error) {
	if oldDir == "" || newDir == "" || filepath.Clean(oldDir) == filepath.Clean(newDir) {
		return false, nil
	}
	if st, err := os.Stat(oldDir); err != nil || !st.IsDir() {
		return false, nil
	}
	if _, err := os.Stat(newDir); err == nil {
		return false, nil // a nova já existe: não mistura
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(newDir), 0o755); err != nil {
		return false, err
	}
	if err := os.Rename(oldDir, newDir); err == nil {
		return true, nil
	}
	tmp := newDir + ".migrando"
	_ = os.RemoveAll(tmp)
	if err := copyTree(oldDir, tmp); err != nil {
		_ = os.RemoveAll(tmp)
		return false, err
	}
	if err := os.Rename(tmp, newDir); err != nil {
		_ = os.RemoveAll(tmp)
		return false, err
	}
	_ = os.RemoveAll(oldDir)
	return true, nil
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		switch {
		case info.IsDir():
			return os.MkdirAll(target, 0o755)
		case info.Mode()&os.ModeSymlink != 0:
			return nil // travas do navegador (SingletonLock…): não servem para nada
		}
		return copyFile(p, target, info.Mode().Perm())
	})
}

func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
