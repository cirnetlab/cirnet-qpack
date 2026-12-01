package qpack

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// requestTrace holds the header blocks of a real HTTP/3 request trace
// (example/fb-req-hq.out.0.0.0, encoded without a dynamic table)
// and the header fields they decode to.
type requestTrace struct {
	blocks  [][]byte
	headers [][]HeaderField
}

func loadRequestTrace(b *testing.B) requestTrace {
	b.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		b.Fatal("failed to get current frame")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(filename), "example", "fb-req-hq.out.0.0.0"))
	if err != nil {
		b.Fatalf("failed to read request trace: %v", err)
	}

	var trace requestTrace
	// Each block is prefixed by a 8-byte stream ID and a 4-byte length (big endian).
	for len(data) > 0 {
		if len(data) < 12 {
			b.Fatal("truncated block prefix")
		}
		length := int(binary.BigEndian.Uint32(data[8:12]))
		data = data[12:]
		if len(data) < length {
			b.Fatal("truncated block")
		}
		block := data[:length]
		data = data[length:]

		var hfs []HeaderField
		decodeFn := NewDecoder().Decode(block)
		for {
			hf, err := decodeFn()
			if err == io.EOF {
				break
			}
			if err != nil {
				b.Fatalf("failed to decode request trace: %v", err)
			}
			hfs = append(hfs, hf)
		}
		trace.blocks = append(trace.blocks, block)
		trace.headers = append(trace.headers, hfs)
	}
	return trace
}

func BenchmarkDecoderRequestTrace(b *testing.B) {
	trace := loadRequestTrace(b)
	b.ReportAllocs()

	decoder := NewDecoder()
	hdr := make(map[string]string)
	for b.Loop() {
		for _, block := range trace.blocks {
			decodeFn := decoder.Decode(block)
			for {
				hf, err := decodeFn()
				if err != nil {
					if err == io.EOF {
						break
					}
					b.Fatalf("unexpected error: %v", err)
				}
				hdr[hf.Name] = hf.Value
			}
			clear(hdr)
		}
	}
}

func BenchmarkEncoder(b *testing.B) {
	b.Run("literal field without name reference", func(b *testing.B) {
		benchmarkEncoder(b, literalFieldWithoutNameReference.Expected)
	})

	b.Run("literal field with name reference", func(b *testing.B) {
		benchmarkEncoder(b, literalFieldWithNameReference.Expected)
	})

	b.Run("indexed field", func(b *testing.B) {
		benchmarkEncoder(b, indexedField.Expected)
	})

	b.Run("request headers", func(b *testing.B) {
		benchmarkEncoder(b, []HeaderField{
			{Name: ":method", Value: "GET"},
			{Name: ":scheme", Value: "https"},
			{Name: ":authority", Value: "www.example.com"},
			{Name: ":path", Value: "/index.html"},
			{Name: "user-agent", Value: "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0"},
			{Name: "accept", Value: "*/*"},
			{Name: "accept-encoding", Value: "gzip, deflate, br"},
			{Name: "accept-language", Value: "en-US,en;q=0.5"},
			{Name: "cookie", Value: "session=0123456789abcdef; theme=dark"},
			{Name: "x-request-id", Value: "6f1c2a3e-8b4d-4e5f-9a6b-7c8d9e0f1a2b"},
		})
	})
}

func benchmarkEncoder(b *testing.B, hfs []HeaderField) {
	b.ReportAllocs()

	buf := &bytes.Buffer{}
	encoder := NewEncoder(buf)
	for b.Loop() {
		buf.Reset()
		for _, hf := range hfs {
			if err := encoder.WriteField(hf); err != nil {
				b.Fatalf("unexpected error: %v", err)
			}
		}
		if err := encoder.Close(); err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

func BenchmarkEncoderRequestTrace(b *testing.B) {
	trace := loadRequestTrace(b)
	b.ReportAllocs()

	buf := &bytes.Buffer{}
	encoder := NewEncoder(buf)
	for b.Loop() {
		for _, hfs := range trace.headers {
			buf.Reset()
			for _, hf := range hfs {
				if err := encoder.WriteField(hf); err != nil {
					b.Fatalf("unexpected error: %v", err)
				}
			}
			if err := encoder.Close(); err != nil {
				b.Fatalf("unexpected error: %v", err)
			}
		}
	}
}
