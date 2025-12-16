package main

/*
#cgo CFLAGS: -std=c2x -Wall -Wextra -Werror -Wno-error=unused-variable

#define _GNU_SOURCE

#include <stdint.h>
#include <pthread.h>
#include <unistd.h>
#include <stdio.h>
#include <stdlib.h>
#include <signal.h>
#include <string.h>

// C function that causes a segmentation fault by accessing invalid memory
void crash_from_c() {
	volatile int *ptr = (int *)0xdeadbeef;
	int value = *ptr;  // This will cause a SIGSEGV
	(void)value;  // Suppress unused variable warning
}

// Thread function that sleeps, prints, then crashes
void* crash_thread_func(void* arg) {
	(void)arg;  // Suppress unused parameter warning
	sleep(1);  // Sleep for 1 second
	printf("Background C thread about to crash...\n");
	fflush(stdout);

	volatile int *ptr = (int *)0xdeadbeef;
	int value = *ptr;  // This will cause a SIGSEGV
	(void)value;  // Suppress unused variable warning
	return NULL;
}

// Spawns a pthread that will crash after 1 second
void crash_from_background_thread() {
	pthread_t thread;
	int result = pthread_create(&thread, NULL, crash_thread_func, NULL);
	if (result != 0) {
		fprintf(stderr, "Failed to create thread\n");
		return;
	}
	// Don't join - let it run in the background
	pthread_detach(thread);
}

// Store the old signal handler
static struct sigaction old_sigsegv_handler;

// C signal handler for SIGSEGV
void c_sigsegv_handler(int sig, siginfo_t *info, void *ucontext) {
	// INCORRECT: printf/fflush/fprintf are not async-signal-safe!
	printf("C signal handler caught SIGSEGV (signal %d, addr: %p)\n", sig, info->si_addr);
	fflush(stdout);

	// Call the old (Go) signal handler
	if (old_sigsegv_handler.sa_flags & SA_SIGINFO) {
		if (old_sigsegv_handler.sa_sigaction != NULL) {
			old_sigsegv_handler.sa_sigaction(sig, info, ucontext);
		} else {
			fprintf(stderr, "Old signal handler is NULL\n");
			fflush(stderr);
			_exit(42);
		}
	} else {
		if (old_sigsegv_handler.sa_handler != NULL &&
		    old_sigsegv_handler.sa_handler != SIG_DFL &&
		    old_sigsegv_handler.sa_handler != SIG_IGN) {
			old_sigsegv_handler.sa_handler(sig);
		} else {
			fprintf(stderr, "Old signal handler is NULL\n");
			fflush(stderr);
			_exit(42);
		}
	}
}

// Install C signal handler for SIGSEGV with SA_ONSTACK
// "If the non-Go code installs any signal handlers, it must use the SA_ONSTACK flag with sigaction.
// [...] Go programs routinely run with a limited stack, and therefore set up an alternate signal
// stack."
// See: https://pkg.go.dev/os/signal#hdr-Go_programs_that_use_cgo_or_SWIG
int install_c_sigsegv_handler() {
	// Check for existing alternate signal stack
	stack_t old_stack;
	if (sigaltstack(NULL, &old_stack) != 0) {
		perror("sigaltstack query failed");
		return -1;
	}

	if (old_stack.ss_flags & SS_DISABLE) {
		printf("No alternate signal stack exists, creating one...\n");

		// Allocate and install alternate signal stack
		stack_t new_stack;
		new_stack.ss_sp = malloc(SIGSTKSZ);
		if (new_stack.ss_sp == NULL) {
			fprintf(stderr, "Failed to allocate alternate signal stack\n");
			return -1;
		}
		new_stack.ss_size = SIGSTKSZ;
		new_stack.ss_flags = 0;

		if (sigaltstack(&new_stack, NULL) != 0) {
			perror("sigaltstack installation failed");
			free(new_stack.ss_sp);
			return -1;
		}
		printf("Alternate signal stack installed (size: %zu bytes)\n", new_stack.ss_size);
	} else {
		printf("Alternate signal stack already exists (size: %zu bytes, flags: 0x%x)\n",
		       old_stack.ss_size, old_stack.ss_flags);
	}

	// Install signal handler
	struct sigaction sa;
	memset(&sa, 0, sizeof(sa));

	sa.sa_sigaction = c_sigsegv_handler;
	sa.sa_flags = SA_SIGINFO | SA_ONSTACK;
	sigemptyset(&sa.sa_mask);

	if (sigaction(SIGSEGV, &sa, &old_sigsegv_handler) != 0) {
		perror("sigaction failed");
		return -1;
	}

	printf("C signal handler installed for SIGSEGV with SA_ONSTACK\n");
	return 0;
}
*/
import "C"

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// cgoCrash calls the C function that causes a segmentation fault
func cgoCrash() {
	C.crash_from_c()
}

// cgoCrashBackgroundThread spawns a C pthread that crashes after 1 second
func cgoCrashBackgroundThread() {
	C.crash_from_background_thread()
}

// installCSignalHandler installs a C signal handler for SIGSEGV
func installCSignalHandler() {
	C.install_c_sigsegv_handler()
}

func main() {
	crashDelay := flag.Duration("crashDelay", 3*time.Second, "Time to wait before crashing")
	useCgoCrash := flag.Bool("cgoCrash", false, "Crash from C code instead of Go code")
	useCgoCrashBackgroundThread := flag.Bool("cgoCrashBackgroundThread", false, "Crash from C background thread (pthread)")
	cgoCatchSigsegv := flag.Bool("cgoCatchSigsegv", false, "Install C signal handler that catches SIGSEGV")
	noGoHandler := flag.Bool("noGoHandler", false, "Disable Go signal handler")
	flag.Parse()

	fmt.Printf("cgosigsegvhandling will crash in %v\n", *crashDelay)

	var sigChan chan os.Signal
	if !*noGoHandler {
		fmt.Println("Go signal handler enabled - attempting to catch SIGSEGV")
		sigChan = make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGSEGV)

		// Install C signal handler if requested (after Go handler is installed)
		if *cgoCatchSigsegv {
			installCSignalHandler()
		}

		var signalCount atomic.Int32
		go func() {
			for sig := range sigChan {
				count := signalCount.Add(1)
				fmt.Printf("Caught signal: %v (count: %d) - ignoring and continuing...\n", sig, count)

				if count >= 10 {
					fmt.Println("Received 10 signals, exiting...")
					os.Exit(0)
				}
			}
		}()
	} else {
		fmt.Println("Go signal handler disabled")
		// Install C signal handler if requested (no Go handler to chain to)
		if *cgoCatchSigsegv {
			installCSignalHandler()
		}
	}

	// Start goroutine that will crash after the delay
	go func() {
		time.Sleep(*crashDelay)

		if *useCgoCrashBackgroundThread {
			// Crash from C background thread (pthread)
			fmt.Println("Spawning C background thread that will crash in 1 second...")
			cgoCrashBackgroundThread()
		} else if *useCgoCrash {
			// Crash from C code
			fmt.Println("Crashing from C code...")
			cgoCrash()
		} else {
			// Convert to unsafe pointer and dereference at an invalid address
			// This will cause a segmentation fault from Go code
			fmt.Println("Crashing from Go code...")
			unsafePtr := unsafe.Pointer(uintptr(0xdeadbeef))
			value := *(*int)(unsafePtr)

			// This line will never be reached
			fmt.Println("Value:", value)
		}
	}()

	// Main goroutine logs every second
	for {
		fmt.Println("waiting ...")
		time.Sleep(1 * time.Second)
	}
}
