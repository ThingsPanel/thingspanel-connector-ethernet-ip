# Verified tests — 2026-12-27

Go 1.25.5 Linux amd64, SDK v1.1.0; `go test -p=2 -count=1 -v ./...` succeeded (4 test functions: actual local gologix wire read, wrong/missing tag rejection and changing REAL value, HTTP health/form, binding/token lifecycle). `go build -p=2 -buildvcs=false .` succeeded. Test fixture was a loopback server, not a physical Rockwell controller. No platform installation, signed release, Docker image build, live device or long-run acceptance, and no downlink implementation. Read-only scalar Logix/CIP scope; not all EtherNet/IP devices or classes.
