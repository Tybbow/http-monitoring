//go:build !unix

package logging

import (
	"errors"
	"os"
)

func lockFile(*os.File) error   { return nil }
func unlockFile(*os.File) error { return nil }

func diskFree(string) (uint64, uint64, error) {
	return 0, 0, errors.New("espace disque non disponible sur ce système")
}
