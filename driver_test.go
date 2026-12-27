package main

import (
	"context"
	"github.com/danomagnum/gologix"
	"net"
	"testing"
	"time"
)

func TestWireRead(t *testing.T) {
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	router := &gologix.PathRouter{}
	p := &gologix.MapTagProvider{}
	path, err := gologix.ParsePath("1,0")
	if err != nil {
		t.Fatal(err)
	}
	router.Handle(path.Bytes(), p)
	if err = p.TagWrite("power", float32(42.5)); err != nil {
		t.Fatal(err)
	}
	if err = p.TagWrite("counter", int32(123)); err != nil {
		t.Fatal(err)
	}
	server := gologix.NewServer(router)
	go server.Serve(tcp, udp)
	cfg := map[string]any{"source_id": "fixture", "host": "127.0.0.1", "port": tcp.Addr().(*net.TCPAddr).Port, "tags": []any{map[string]any{"name": "power", "address": "power", "type": "REAL"}, map[string]any{"name": "counter", "address": "counter", "type": "DINT"}}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ds, err := Discover(ctx, cfg)
	if err != nil || len(ds) != 1 || ds[0].ID != "plc" {
		t.Fatalf("discovery: %#v %v", ds, err)
	}
	out, err := Collect(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if out["plc"]["power"] != float32(42.5) || out["plc"]["counter"] != int32(123) {
		t.Fatalf("values %#v", out)
	}
	if err = p.TagWrite("power", float32(12.25)); err != nil {
		t.Fatal(err)
	}
	out, err = Collect(ctx, cfg)
	if err != nil || out["plc"]["power"] != float32(12.25) {
		t.Fatalf("updated values %#v %v", out, err)
	}
	cfg["tags"] = []any{map[string]any{"name": "missing", "address": "missing", "type": "INT"}}
	if _, err = Collect(ctx, cfg); err == nil {
		t.Fatal("unexpected missing tag success")
	}
}
func TestInvalidConfig(t *testing.T) {
	if _, e := Collect(context.Background(), map[string]any{}); e == nil {
		t.Fatal("must reject empty config")
	}
}
