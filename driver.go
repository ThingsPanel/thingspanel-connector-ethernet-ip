package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/danomagnum/gologix"
	"math"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type plcTag struct{ Name, Address, Type string }

var tagName = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]{0,79}$")
var tagAddress = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_:.\\[\\],]{0,127}$")
var types = []string{"BOOL", "SINT", "INT", "DINT", "LINT", "USINT", "UINT", "UDINT", "ULINT", "REAL", "LREAL"}

func Schema() map[string]any {
	return map[string]any{"type": "object", "title": "EtherNet/IP CIP", "required": []string{"source_id", "host", "tags"}, "properties": map[string]any{
		"source_id": map[string]any{"type": "string"}, "host": map[string]any{"type": "string", "title": "PLC host"},
		"port": map[string]any{"type": "integer", "default": 44818, "minimum": 1, "maximum": 65535}, "slot": map[string]any{"type": "integer", "default": 0, "minimum": 0, "maximum": 255},
		"direct_path": map[string]any{"type": "boolean", "default": false, "title": "No backplane path"},
		"timeout_ms":  map[string]any{"type": "integer", "default": 2000, "minimum": 100, "maximum": 5000},
		"tags":        map[string]any{"type": "array", "minItems": 1, "maxItems": 32, "items": map[string]any{"type": "object", "required": []string{"name", "address", "type"}, "properties": map[string]any{"name": map[string]any{"type": "string"}, "address": map[string]any{"type": "string"}, "type": map[string]any{"type": "string", "enum": types}}}},
	}}
}
func bounded(v any, d, lo, hi int) (int, error) {
	if v == nil {
		return d, nil
	}
	n, e := strconv.Atoi(fmt.Sprint(v))
	if e != nil || n < lo || n > hi {
		return 0, errors.New("integer out of bounds")
	}
	return n, nil
}
func parseTags(cfg map[string]any) ([]plcTag, error) {
	if value(cfg, "source_id") == "" {
		return nil, errors.New("source_id required")
	}
	raw, ok := cfg["tags"].([]any)
	if !ok || len(raw) == 0 || len(raw) > 32 {
		return nil, errors.New("provide 1..32 tags")
	}
	tags := []plcTag{}
	seen := map[string]bool{}
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, errors.New("tag must be object")
		}
		t := plcTag{value(m, "name"), value(m, "address"), strings.ToUpper(value(m, "type"))}
		if !tagName.MatchString(t.Name) || !tagAddress.MatchString(t.Address) || seen[t.Name] || t.Name == "observed_at" {
			return nil, errors.New("invalid or duplicate tag")
		}
		valid := false
		for _, typ := range types {
			if typ == t.Type {
				valid = true
			}
		}
		if !valid {
			return nil, errors.New("unsupported tag type")
		}
		seen[t.Name] = true
		tags = append(tags, t)
	}
	return tags, nil
}
func newClient(cfg map[string]any) (*gologix.Client, error) {
	host := value(cfg, "host")
	if host == "" || strings.ContainsAny(host, " /\t\n") {
		return nil, errors.New("invalid host")
	}
	port, e := bounded(cfg["port"], 44818, 1, 65535)
	if e != nil {
		return nil, e
	}
	slot, e := bounded(cfg["slot"], 0, 0, 255)
	if e != nil {
		return nil, e
	}
	ms, e := bounded(cfg["timeout_ms"], 2000, 100, 5000)
	if e != nil {
		return nil, e
	}
	c := gologix.NewClient(net.JoinHostPort(host, strconv.Itoa(port)))
	c.SocketTimeout = time.Duration(ms) * time.Millisecond
	c.AutoConnect = false
	c.KeepAliveAutoStart = false
	if yes, _ := cfg["direct_path"].(bool); yes {
		c.Controller.Path = &bytes.Buffer{}
	} else {
		c.Controller.Path, e = gologix.ParsePath(fmt.Sprintf("1,%d", slot))
		if e != nil {
			return nil, e
		}
	}
	return c, nil
}
func readOne(ctx context.Context, c *gologix.Client, t plcTag) (any, error) {
	var dst any
	switch t.Type {
	case "BOOL":
		dst = new(bool)
	case "SINT":
		dst = new(int8)
	case "INT":
		dst = new(int16)
	case "DINT":
		dst = new(int32)
	case "LINT":
		dst = new(int64)
	case "USINT":
		dst = new(uint8)
	case "UINT":
		dst = new(uint16)
	case "UDINT":
		dst = new(uint32)
	case "ULINT":
		dst = new(uint64)
	case "REAL":
		dst = new(float32)
	case "LREAL":
		dst = new(float64)
	default:
		return nil, errors.New("unsupported type")
	}
	if err := c.ReadWithContext(ctx, t.Address, dst); err != nil {
		return nil, err
	}
	switch v := dst.(type) {
	case *bool:
		return *v, nil
	case *int8:
		return *v, nil
	case *int16:
		return *v, nil
	case *int32:
		return *v, nil
	case *int64:
		return *v, nil
	case *uint8:
		return *v, nil
	case *uint16:
		return *v, nil
	case *uint32:
		return *v, nil
	case *uint64:
		return *v, nil
	case *float32:
		if !math.IsNaN(float64(*v)) && !math.IsInf(float64(*v), 0) {
			return *v, nil
		}
	case *float64:
		if !math.IsNaN(*v) && !math.IsInf(*v, 0) {
			return *v, nil
		}
	}
	return nil, errors.New("invalid value")
}
func Collect(ctx context.Context, cfg map[string]any) (map[string]map[string]any, error) {
	tags, err := parseTags(cfg)
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	c, err := newClient(cfg)
	if err != nil {
		return nil, err
	}
	if err = c.Connect(); err != nil {
		return nil, fmt.Errorf("CIP session: %w", err)
	}
	defer c.Disconnect()
	data := map[string]any{}
	for _, t := range tags {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		v, e := readOne(ctx, c, t)
		if e != nil {
			return nil, fmt.Errorf("read %s: %w", t.Name, e)
		}
		data[t.Name] = v
	}
	data["observed_at"] = time.Now().UTC().Format(time.RFC3339Nano)
	return map[string]map[string]any{"plc": data}, nil
}
func Discover(ctx context.Context, cfg map[string]any) ([]Device, error) {
	if _, err := Collect(ctx, cfg); err != nil {
		return nil, err
	}
	return []Device{{ID: "plc", Name: value(cfg, "source_id"), Description: "Configured CIP controller and scalar tags"}}, nil
}
