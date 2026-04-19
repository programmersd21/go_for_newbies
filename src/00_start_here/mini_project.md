# Mini Project: System Info CLI

## Goal
Build a CLI tool that prints system information.

## Output
```
Go Version: go1.22.0
OS: linux
Architecture: amd64
CPUs: 8
```

## Steps
1. Create `sysinfo/main.go`
2. Import `runtime` and `fmt`
3. Print: Go version, OS, arch, CPU count (`runtime.NumCPU()`)
4. Build with `go build -o sysinfo`
5. Run `./sysinfo`

## Bonus
Add a `--json` flag that outputs JSON format.
