package executor

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/types"
)

// Run executes the user code as a child process.
func Run(ctx context.Context, job types.Job, limits types.ResourceLimits) (*types.ExecutionResult, error) {
	// I'm losing it, it's 5 am and im dying
	// TODO!!! Fix the parsing for run commands, they need to be parsed into command + args properly
	// TODO: Make a sentinel for the memory probe -1 error case
	// TODO: Recheck error handling and reporting, I missed a few cases probably
	// TODO: Assign a context with timeout to the memory probe
	// TODO: Accept resource limits from limits.go and enforce them
	// TODO: Implement Webhook callback after execution
	// TODO? Sanitize code input?
	// I probaly forgot something
	result := &types.ExecutionResult{
		JobID: job.ID,
		//Metrics to be defined and tracked
	}
	// Write code to temporary file
	codepath := os.Getenv("CODE_PATH")
	codepath = strings.TrimSpace(codepath)
	if outerr := os.WriteFile(codepath, []byte(job.Code), 0644); outerr != nil {
		result.Status = "Internal Error - File Write Failed"
		result.Stderr = outerr.Error()
		return result, outerr
	}

	//Possible Compilation Step - C, C++, Java, etc.
	compilercmd := os.Getenv("COMPILER_CMD")
	if compilercmd != "" {
		compilercmd = strings.TrimSpace(compilercmd)
		interimcmd := exec.Command(compilercmd, codepath)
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
	execcmd := os.Getenv("EXEC_CMD")
	execcmd = strings.TrimSpace(execcmd)

	cmd := exec.CommandContext(ctx, execcmd) // args might be added later here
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
			resource_usage, syserr := sysUsage.(*syscall.Rusage)
			if syserr {
				result.Metrics.MemPeakKB = resource_usage.Maxrss
			}
		}
	} else {
		if memErr != nil {
			result.Status = "Internal Error - gopsutil failed."
			return result, memErr
		}
		result.Metrics.MemPeakKB = <-memChan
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
	result.Stdout = strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	result.Stderr = stderr.String()
	result.Metrics.ExecTimeMs = time.Since(startTime).Milliseconds()
	return result, nil
}

func getMemoryUsageKB(ctx context.Context, pid int32, ival time.Duration) (<-chan int64, error) {
	send := make(chan int64, 1)
	go func() {
		defer close(send)
		var maxRSS int64 = 0
		ticker := time.NewTicker(ival)
		proc, err := process.NewProcess(pid)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err != nil {
					// send error marker and exit goroutine
					send <- -1
					return
				}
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
