//go:build unix

package logging

import (
	"os"
	"syscall"
)

// lockFile prend un verrou exclusif sur le fichier (bloquant) : la rotation ne se fait que par un processus à la fois.
func lockFile(f *os.File) error   { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX) }
func unlockFile(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }

// diskFree : octets libres et octets totaux du disque qui porte dir.
func diskFree(dir string) (free, total uint64, err error) {
	var st syscall.Statfs_t
	if err = syscall.Statfs(dir, &st); err != nil {
		return 0, 0, err
	}
	return st.Bavail * uint64(st.Bsize), st.Blocks * uint64(st.Bsize), nil
}
