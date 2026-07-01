package main

import (
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// stub to be launched as a child process to set resource limits and then exec the user code
func main() {

	type limits struct {
		Timeout  int
		MemoryMB int
		Nproc    int
		fileops  int
	}
	sep := -1
	argin := os.Args[1:]
	for i, arg := range argin {
		if arg == "--" {
			sep = i
		}
	}

	if sep < 0 {
		os.Exit(2)
	}
	limitargs := argin[0:sep]
	execargs := argin[sep+1:]
	if len(limitargs) == 0 || len(execargs) == 0 {
		os.Exit(2)
	}
	var lim limits
	for _, l := range limitargs {
		if !strings.HasPrefix(l, "--") {
			os.Exit(2)
		}
		kv := strings.SplitN(l[2:], "=", 2)
		if len(kv) != 2 {
			os.Exit(2)
		}
		key := kv[0]
		value := kv[1]
		switch key {
		case "cpu-ms":
			// parse value to int
			var err error
			lim.Timeout, err = strconv.Atoi(value)
			if err != nil {
				os.Exit(2)
			}
		case "mem-mb":
			var err error
			lim.MemoryMB, err = strconv.Atoi(value)
			if err != nil {
				os.Exit(2)
			}
		case "nproc":
			var err error
			lim.Nproc, err = strconv.Atoi(value)
			if err != nil {
				os.Exit(2)
			}
		case "fileops":
			var err error
			lim.fileops, err = strconv.Atoi(value)
			if err != nil {
				os.Exit(2)
			}
		default:
			os.Exit(2)
		}
	}
	// Set resource limits
	cputimeRstruct := unix.Rlimit{
		Cur: uint64(lim.Timeout / 1000),                              // Convert milliseconds to seconds
		Max: uint64((lim.Timeout + (lim.Timeout * 30 / 100)) / 1000), // Slightly higher max limit
	}
	cputimeerr := unix.Setrlimit(unix.RLIMIT_CPU, &cputimeRstruct)
	if cputimeerr != nil {
		os.Exit(1)
	}
	// Set Memory limit
	memRstruct := unix.Rlimit{
		Cur: uint64(lim.MemoryMB * 1024 * 1024),                         // Convert MB to Bytes
		Max: uint64((lim.MemoryMB + lim.MemoryMB*30/100) * 1024 * 1024), // Linear increase is 30% of buffer
	}
	memerr := unix.Setrlimit(unix.RLIMIT_AS, &memRstruct)
	if memerr != nil {
		os.Exit(1)
	}
	fileopstruct := unix.Rlimit{
		Cur: uint64(lim.fileops),
		Max: uint64(lim.fileops * 2),
	}
	fileoperr := unix.Setrlimit(unix.RLIMIT_NOFILE, &fileopstruct)
	if fileoperr != nil {
		os.Exit(1)
	}
	nprocstruct := unix.Rlimit{
		Cur: uint64(lim.Nproc),
		Max: uint64(lim.Nproc * 2),
	}
	nprocerr := unix.Setrlimit(unix.RLIMIT_NPROC, &nprocstruct)
	if nprocerr != nil {
		os.Exit(1)
	}
	unix.Setrlimit(unix.RLIMIT_CORE, &unix.Rlimit{Cur: 0, Max: 0}) // Disable core dumps for security
	// Exec the user code
	execpath := execargs[0]
	execargs = execargs[1:]
	unix.Exec(execpath, execargs, os.Environ())
	os.Exit(123)
}
