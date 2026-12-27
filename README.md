# EtherNet/IP (CIP) read-only ThingsPanel connector (candidate)

Apache-2.0 connector, built on gologix v0.45.0-beta (MIT) and ThingsPanel Go SDK v1.1.0. It reads configured scalar Logix tags as CIP Class 3 explicit messages over TCP 44818. Supports configured backplane slot or direct route. Not generic I/O assembly, implicit Class 1 traffic, controller browsing, PCCC, vendor-specific PLC families, or writes. No controller mode changes.

Service access configuration:
```json
{"source_id":"line01","host":"192.0.2.10","slot":0,"port":44818,"timeout_ms":2000,"tags":[{"name":"power","address":"Power","type":"REAL"},{"name":"counter","address":"Count","type":"DINT"}]}
```

Each configured source returns one device; use an unchanging source_id per source. The field name maps to a telemetry property (native scalar type, engineering units as configured by PLC). observed_at is host collection time, not PLC event timestamp. Collection failure suppresses the entire snapshot rather than fabricating values. Read only from explicitly authorized PLCs. Standard network segmentation is required; no encryption or PLC-level credentials.

Sources: [Rockwell Logix data access](https://literature.rockwellautomation.com/idc/groups/literature/documents/pm/1756-pm020_-en-p.pdf), [gologix source and API](https://github.com/danomagnum/gologix/tree/v0.45.0-beta).

Run `go test ./...` and `go build .`; fixture uses a real loopback CIP server with known tags and changed values and rejects an unknown tag. Use manifest and catalog example for isolated release packaging; placeholders must be replaced by signed release metadata. Actual ThingsPanel installation and controller-family compatibility not tested. No claim of stable/production release.
