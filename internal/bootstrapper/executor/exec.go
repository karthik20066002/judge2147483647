package executor

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/types"
)

// Run executes the user code as a child process.
func Run(ctx context.Context, job types.Job, limits types.ResourceLimits) (*types.ExecutionResult, error) {
	// TODO: Recheck error handling and reporting, I missed a few cases probably
	// TODO: Accept resource limits from limits.go and enforce them
	// TODO: Implement Webhook callback after execution
	// TODO? Sanitize code input?
	// I probaly forgot something
	result := &types.ExecutionResult{
		JobID:   job.ID,
		Metrics: types.Metrics{},
	}
	// Write code to temporary file
	codepath := os.Getenv("CODE_PATH")
	codepath = strings.TrimSpace(codepath)
	if outerr := os.WriteFile(codepath, []byte(job.Code), 0600); outerr != nil {
		result.Status = "Internal Error - File Write Failed"
		result.Stderr = outerr.Error()
		return result, outerr
	}

	//Possible Compilation Step - C, C++, Java, etc.
	compilercmd := strings.TrimSpace(os.Getenv("COMPILER_CMD"))
	fields := strings.Fields(compilercmd)
	if len(fields) > 0 {
		compilercmd = fields[0]
		compilerargs := fields[1:]
		interimcmd := exec.Command(compilercmd, compilerargs...) // args added
		var stderr strings.Builder
		interimcmd.Stderr = &stderr
		err := interimcmd.Run()
		if err != nil {
			result.Status = "Compilation Error"
			result.Stderr = stderr.String()
			return result, err
		}
	}
	// Set up context with timeout
	timeout := time.Duration(limits.Timeout) * time.Millisecond
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Setting up execution command
	execcmd := strings.TrimSpace(os.Getenv("EXEC_CMD"))
	execparts := strings.Fields(execcmd) // Split command into binary + args
	stublaunch := "./stub"
	stubargs := []string{
		"--cpu-ms=" + strconv.Itoa(limits.Timeout),
		"--mem-mb=" + strconv.Itoa(limits.MemoryMB),
		"--nproc=" + "5",   //hardcoded for now
		"--fileops=" + "3", //hardcoded for now
		"--",
	}
	stubargs = append(stubargs, execparts...)                // Append all parts of the command
	cmd := exec.CommandContext(ctx, stublaunch, stubargs...) // args added
	var stdout, stderr strings.Builder
	stdinData := strings.Join(job.Stdin, "\n")

	//Set up I/O pipes
	cmd.Stdin = strings.NewReader(stdinData)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	flag := wait4check()
	startTime := time.Now()
	err := cmd.Start()
	if err != nil {
		result.Status = "Internal Error - Execution Start Failed"
		result.Stderr = err.Error()
		return result, err
	}
	pid := cmd.Process.Pid
	pollCtx, pollCancel := context.WithCancel(ctx)
	var memChan <-chan int64
	var memErr error

	var waiterr error
	if !flag {
		memChan, memErr = getMemoryUsageKB(pollCtx, int32(pid), 10*time.Millisecond)
		if memErr != nil {
			_ = cmd.Process.Kill()
			result.Status = "Internal Error - gopsutil failed."
			pollCancel()
			return result, memErr
		}
	}
	waiterr = cmd.Wait()
	pollCancel()
	if flag {
		if cmd.ProcessState != nil {
			sysUsage := cmd.ProcessState.SysUsage()
			resource_usage, ok := sysUsage.(*syscall.Rusage)
			if ok {
				result.Metrics.MemPeakKB = resource_usage.Maxrss
				result.Metrics.ExecTimeMs = resource_usage.Utime.Usec/1000 + resource_usage.Stime.Usec/1000
			}
		}
	} else {
		if memErr != nil {
			result.Status = "Internal Error - gopsutil failed."
			return result, memErr
		}
		result.Metrics.MemPeakKB = <-memChan
		if result.Metrics.MemPeakKB == -1 {
			result.Status = "Internal Error - gopsutil failed."
			return result, memErr
		}
	}
	if ctx.Err() == context.DeadlineExceeded {
		result.Status = "Timeout"
		result.Stderr = stderr.String()
		return result, waiterr
	}
	if waiterr != nil {
		result.Status = "Runtime Error"
		result.Stderr = stderr.String()
		return result, waiterr
	}
	result.Status = "OK"
	outStr := strings.TrimSuffix(stdout.String(), "\n")
	if outStr == "" {
		result.Stdout = nil
	} else {
		result.Stdout = strings.Split(outStr, "\n")
	}
	result.Stderr = stderr.String()
	if flag {
		result.Metrics.ExecTimeMs = time.Since(startTime).Milliseconds()
	}
	job.WebhookURL = strings.TrimSpace(job.WebhookURL)
	return result, nil
}

func getMemoryUsageKB(ctx context.Context, pid int32, ival time.Duration) (<-chan int64, error) {
	send := make(chan int64, 1)
	go func() {
		defer close(send)
		var maxRSS int64 = 0
		ticker := time.NewTicker(ival)
		defer ticker.Stop()
		proc, err := process.NewProcess(pid)
		if err != nil {
			// send error marker and exit goroutine
			send <- -1
			return
		}
		for {
			select {
			case <-ticker.C:
				memInfo, err := proc.MemoryInfo()
				if err != nil {
					send <- -1
					return
				}
				if int64(memInfo.RSS) > maxRSS {
					maxRSS = int64(memInfo.RSS)
				}
			case <-ctx.Done():
				// execution finished, so says the context, so we wrap up
				send <- maxRSS / 1024
				return
			}
		}
	}()
	return send, nil
}

func wait4check() bool {
	var ws syscall.WaitStatus
	var ru syscall.Rusage
	_, err := syscall.Wait4(-1, &ws, syscall.WNOHANG, &ru)
	if err == nil {
		return true //no error -- syscall works fine
	}
	if errno, ok := err.(syscall.Errno); ok {
		if errno == syscall.ENOSYS {
			return false //syscall not supported
		}
		return true //other errors
	}
	return false
}
