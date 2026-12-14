package github

import (
	"io/fs"
	"path/filepath"
)

// LocalTree lists the files and directories under root as slash-separated
// paths, the shape of a GitHub tree, so relative links are checked against the
// checkout and not against the default branch.
// shortcut: skips .git and node_modules only and ignores .gitignore, so an ignored file still counts as present.
func LocalTree(root string) (map[string]bool, error) {
	files := make(map[string]bool)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == "." {
			return err
		}
		files[filepath.ToSlash(rel)] = true
		return nil
	})
	return files, err
}
