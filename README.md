# gosigsegvhandling a demonstration of Go handling SIGSEGV

This program crashes while attempting to catch `SIGSEGV` using the `signal.Notify` function. Go does not allow programs to "catch" SIGSEGV normally. This program crashes in 3 different ways:

* Go invalid memory access: result is a runtime panic
* Go calls C function that then has an invalid memory access: result is a runtime panic
* C background thread: SIGSEGV is delivered in a loop until the program exits.
    - The "loop" of SIGSEGV is because the C code attempts to re-execute the instruction when it returns from the signal handler, which causes SIGSEGV again.

You can also pass `-cgoCatchSigsegv` to catch the signal with C code.

See the [signal package documentation](https://pkg.go.dev/os/signal): "Synchronous signals are signals triggered by errors in program execution: SIGBUS, SIGFPE, and SIGSEGV. [...] In general, except as discussed below, Go programs will convert a synchronous signal into a run-time panic."

### Output for Go crash (runtime goroutines truncated)

```
cgosigsegvhandling attempting to catch SIGSEGV; will crash in 3s
waiting ...
waiting ...
waiting ...
waiting ...
Crashing from Go code...
unexpected fault address 0xdeadbeef
fatal error: fault
[signal SIGSEGV: segmentation violation code=0x1 addr=0xdeadbeef pc=0x4a96e2]

goroutine 22 gp=0xc000102e00 m=5 mp=0xc000100008 [running]:
runtime.throw({0x4d1864?, 0x49bbe8?})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/panic.go:1094 +0x48 fp=0xc00006bee8 sp=0xc00006beb8 pc=0x472c08
runtime.sigpanic()
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/signal_unix.go:939 +0x26c fp=0xc00006bf48 sp=0xc00006bee8 pc=0x47434c
main.main.func2()
	/home/bits/gosigsegvhandling/main.go:173 +0xe2 fp=0xc00006bfe0 sp=0xc00006bf48 pc=0x4a96e2
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc00006bfe8 sp=0xc00006bfe0 pc=0x479961
created by main.main in goroutine 1
	/home/bits/gosigsegvhandling/main.go:157 +0x293

goroutine 1 gp=0xc000002380 m=nil [sleep]:
runtime.gopark(0x416802a84e762?, 0xc00011c018?, 0x0?, 0x40?, 0xc?)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/proc.go:460 +0xce fp=0xc000080e50 sp=0xc000080e30 pc=0x472d2e
time.Sleep(0x3b9aca00)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/time.go:363 +0x165 fp=0xc000080ea8 sp=0xc000080e50 pc=0x475ee5
main.main()
	/home/bits/gosigsegvhandling/main.go:183 +0x2d5 fp=0xc000080f50 sp=0xc000080ea8 pc=0x4a95d5
runtime.main()
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/proc.go:285 +0x29d fp=0xc000080fe0 sp=0xc000080f50 pc=0x44109d
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc000080fe8 sp=0xc000080fe0 pc=0x479961

goroutine 20 gp=0xc000102a80 m=6 mp=0xc0000a8008 [syscall]:
runtime.notetsleepg(0x5b5740, 0xffffffffffffffff)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/lock_futex.go:123 +0x29 fp=0xc00006afa0 sp=0xc00006af78 pc=0x415f69
os/signal.signal_recv()
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/sigqueue.go:152 +0x29 fp=0xc00006afc0 sp=0xc00006afa0 pc=0x4744e9
os/signal.loop()
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/os/signal/signal_unix.go:23 +0x13 fp=0xc00006afe0 sp=0xc00006afc0 pc=0x4a9133
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc00006afe8 sp=0xc00006afe0 pc=0x479961
created by os/signal.Notify.func1.1 in goroutine 1
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/os/signal/signal.go:152 +0x1f

goroutine 21 gp=0xc000102c40 m=nil [chan receive]:
runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/proc.go:460 +0xce fp=0xc00006b6a0 sp=0xc00006b680 pc=0x472d2e
runtime.chanrecv(0xc00012e070, 0xc00006b7b8, 0x1)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/chan.go:667 +0x473 fp=0xc00006b718 sp=0xc00006b6a0 pc=0x410d13
runtime.chanrecv2(0x0?, 0x0?)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/chan.go:514 +0x12 fp=0xc00006b740 sp=0xc00006b718 pc=0x410892
main.main.func1()
	/home/bits/gosigsegvhandling/main.go:145 +0x46 fp=0xc00006b7e0 sp=0xc00006b740 pc=0x4a9806
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc00006b7e8 sp=0xc00006b7e0 pc=0x479961
created by main.main in goroutine 1
	/home/bits/gosigsegvhandling/main.go:144 +0x233
exit status 2
```
#### Go crash with C signal handler (abbreviated)

```
cgosigsegvhandling attempting to catch SIGSEGV; will crash in 3s
Alternate signal stack already exists (size: 32768 bytes, flags: 0x0)
C signal handler installed for SIGSEGV with SA_ONSTACK
waiting ...
waiting ...
waiting ...
waiting ...
Crashing from Go code...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
unexpected fault address 0xdeadbeef
fatal error: fault
[signal SIGSEGV: segmentation violation code=0x1 addr=0xdeadbeef pc=0x4a9702]
...
```


### Output for CGo crash (runtime goroutines truncated)

```
cgosigsegvhandling attempting to catch SIGSEGV; will crash in 3s
waiting ...
waiting ...
waiting ...
waiting ...
Crashing from C code...
SIGSEGV: segmentation violation
PC=0x4a9a74 m=5 sigcode=1 addr=0xdeadbeef
signal arrived during cgo execution

goroutine 22 gp=0xc000102e00 m=5 mp=0xc000100008 [syscall]:
runtime.cgocall(0x4a9ce0, 0xc00006df48)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/cgocall.go:167 +0x4b fp=0xc00006df20 sp=0xc00006dee8 pc=0x4710eb
main._Cfunc_crash_from_c()
	_cgo_gotypes.go:60 +0x3a fp=0xc00006df48 sp=0xc00006df20 pc=0x4a929a
main.cgoCrash(...)
	/home/bits/gosigsegvhandling/main.go:148
main.main.func2()
	/home/bits/gosigsegvhandling/main.go:202 +0x8e fp=0xc00006dfe0 sp=0xc00006df48 pc=0x4a96ae
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc00006dfe8 sp=0xc00006dfe0 pc=0x479981
created by main.main in goroutine 1
	/home/bits/gosigsegvhandling/main.go:192 +0x293

goroutine 1 gp=0xc000002380 m=nil [sleep]:
runtime.gopark(0x4173bc66df684?, 0xc00011c018?, 0x0?, 0x20?, 0xc?)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/proc.go:460 +0xce fp=0xc000080e50 sp=0xc000080e30 pc=0x472d4e
time.Sleep(0x3b9aca00)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/time.go:363 +0x165 fp=0xc000080ea8 sp=0xc000080e50 pc=0x475f05
main.main()
	/home/bits/gosigsegvhandling/main.go:218 +0x2d5 fp=0xc000080f50 sp=0xc000080ea8 pc=0x4a95f5
runtime.main()
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/proc.go:285 +0x29d fp=0xc000080fe0 sp=0xc000080f50 pc=0x4410bd
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc000080fe8 sp=0xc000080fe0 pc=0x479981

goroutine 20 gp=0xc000102a80 m=0 mp=0x596320 [syscall]:
runtime.notetsleepg(0x5b5740, 0xffffffffffffffff)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/lock_futex.go:123 +0x29 fp=0xc00006cfa0 sp=0xc00006cf78 pc=0x415f89
os/signal.signal_recv()
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/sigqueue.go:152 +0x29 fp=0xc00006cfc0 sp=0xc00006cfa0 pc=0x474509
os/signal.loop()
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/os/signal/signal_unix.go:23 +0x13 fp=0xc00006cfe0 sp=0xc00006cfc0 pc=0x4a9153
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc00006cfe8 sp=0xc00006cfe0 pc=0x479981
created by os/signal.Notify.func1.1 in goroutine 1
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/os/signal/signal.go:152 +0x1f

goroutine 21 gp=0xc000102c40 m=nil [chan receive]:
runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/proc.go:460 +0xce fp=0xc00006d6a0 sp=0xc00006d680 pc=0x472d4e
runtime.chanrecv(0xc000130070, 0xc00006d7b8, 0x1)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/chan.go:667 +0x473 fp=0xc00006d718 sp=0xc00006d6a0 pc=0x410d33
runtime.chanrecv2(0x0?, 0x0?)
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/chan.go:514 +0x12 fp=0xc00006d740 sp=0xc00006d718 pc=0x4108b2
main.main.func1()
	/home/bits/gosigsegvhandling/main.go:180 +0x46 fp=0xc00006d7e0 sp=0xc00006d740 pc=0x4a9826
runtime.goexit({})
	/home/bits/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.5.linux-amd64/src/runtime/asm_amd64.s:1693 +0x1 fp=0xc00006d7e8 sp=0xc00006d7e0 pc=0x479981
created by main.main in goroutine 1
	/home/bits/gosigsegvhandling/main.go:179 +0x233

rax    0x4a9ce0
rbx    0xc00006df48
rcx    0xc000100008
rdx    0xc00006ded8
rdi    0xc00006df48
rsi    0xc0001021c0
rbp    0xc00006ded8
rsp    0x71839f7fddb8
r8     0xc000100008
r9     0x0
r10    0x1
r11    0x212
r12    0x0
r13    0x7
r14    0xc000102e00
r15    0x9
rip    0x4a9a74
rflags 0x10216
cs     0x33
fs     0x0
gs     0x0
exit status 2
```

### Output for background thread crash with Go signal handler

```
cgosigsegvhandling attempting to catch SIGSEGV; will crash in 3s
waiting ...
waiting ...
waiting ...
waiting ...
Spawning C background thread that will crash in 1 second...
waiting ...
Background C thread about to crash...
Caught signal: segmentation fault (count: 1) - ignoring and continuing...
Caught signal: segmentation fault (count: 2) - ignoring and continuing...
Caught signal: segmentation fault (count: 3) - ignoring and continuing...
Caught signal: segmentation fault (count: 4) - ignoring and continuing...
Caught signal: segmentation fault (count: 5) - ignoring and continuing...
Caught signal: segmentation fault (count: 6) - ignoring and continuing...
Caught signal: segmentation fault (count: 7) - ignoring and continuing...
Caught signal: segmentation fault (count: 8) - ignoring and continuing...
Caught signal: segmentation fault (count: 9) - ignoring and continuing...
Caught signal: segmentation fault (count: 10) - ignoring and continuing...
Received 10 signals, exiting...
```

### Output for background thread crash with no signal handler

```
cgosigsegvhandling attempting to catch SIGSEGV; will crash in 3s
waiting ...
waiting ...
waiting ...
waiting ...
Spawning C background thread that will crash in 1 second...
waiting ...
Background C thread about to crash...
Caught signal: segmentation fault (count: 1) - ignoring and continuing...
Caught signal: segmentation fault (count: 2) - ignoring and continuing...
Caught signal: segmentation fault (count: 3) - ignoring and continuing...
Caught signal: segmentation fault (count: 4) - ignoring and continuing...
Caught signal: segmentation fault (count: 5) - ignoring and continuing...
Caught signal: segmentation fault (count: 6) - ignoring and continuing...
Caught signal: segmentation fault (count: 7) - ignoring and continuing...
Caught signal: segmentation fault (count: 8) - ignoring and continuing...
Caught signal: segmentation fault (count: 9) - ignoring and continuing...
Caught signal: segmentation fault (count: 10) - ignoring and continuing...
Received 10 signals, exiting...
```

#### Output for background thread crash with C signal handler

```
cgosigsegvhandling attempting to catch SIGSEGV; will crash in 3s
Alternate signal stack already exists (size: 32768 bytes, flags: 0x0)
C signal handler installed for SIGSEGV with SA_ONSTACK
waiting ...
waiting ...
waiting ...
waiting ...
Spawning C background thread that will crash in 1 second...
waiting ...
Background C thread about to crash...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Caught signal: segmentation fault (count: 1) - ignoring and continuing...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Caught signal: segmentation fault (count: 2) - ignoring and continuing...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Caught signal: segmentation fault (count: 3) - ignoring and continuing...
Caught signal: segmentation fault (count: 4) - ignoring and continuing...
Caught signal: segmentation fault (count: 5) - ignoring and continuing...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Caught signal: segmentation fault (count: 6) - ignoring and continuing...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Caught signal: segmentation fault (count: 7) - ignoring and continuing...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Caught signal: segmentation fault (count: 8) - ignoring and continuing...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Caught signal: segmentation fault (count: 9) - ignoring and continuing...
Caught signal: segmentation fault (count: 10) - ignoring and continuing...
C signal handler caught SIGSEGV (signal 11, addr: 0xdeadbeef)
Received 10 signals, exiting...
```

### Output for background thread crash without handler

```
cgosigsegvhandling will crash in 3s
Go signal handler disabled
waiting ...
waiting ...
waiting ...
waiting ...
Spawning C background thread that will crash in 1 second...
waiting ...
Background C thread about to crash...
signal: segmentation fault (core dumped)
```
