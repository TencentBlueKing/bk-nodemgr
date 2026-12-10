/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package downloader

import (
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/config"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tracing"
)

func TestMain(m *testing.M) {
	// Pre-initialize global tracing before parallel tests invoke downloader.New
	// concurrently to avoid racing on pkg/tracing.G()'s lazy initialization.
	_ = tracing.G()
	os.Exit(m.Run())
}

func TestDownloadPreservesEscapedPath(t *testing.T) {
	t.Parallel()

	content := []byte("agent package")
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.RequestURI() != "/download/a%2Fb" {
			http.Error(rw, "unexpected request URI", http.StatusBadRequest)
			return
		}

		_, _ = rw.Write(content)
	}))
	defer server.Close()

	downloader, err := New(config.Downloader{
		TraceService: config.TraceService{TraceServiceName: "downloader-test"},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	nCtx := contextx.New(context.Background())
	file, err := downloader.Download(nCtx, server.URL+"/download/a%2Fb", DownloadOptions{
		Filename: "agent.tgz",
		Checksum: Checksum{
			Algorithm: ChecksumAlgorithmMD5,
			Value:     fmt.Sprintf("%x", md5.Sum(content)),
		},
	})
	if err != nil {
		t.Fatalf("Download: %v", err)
	}

	reader, err := file.Content(nCtx)
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	defer func() {
		_ = reader.Close()
	}()

	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(got) != string(content) {
		t.Fatalf("content = %q, want %q", string(got), string(content))
	}
}

func TestDownloadRejectsUnsafeFilename(t *testing.T) {
	t.Parallel()

	downloader, err := New(config.Downloader{
		TraceService: config.TraceService{TraceServiceName: "downloader-test"},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	tests := []struct {
		name     string
		filename string
	}{
		{name: "parent traversal", filename: "../../../etc/passwd"},
		{name: "absolute path", filename: "/tmp/passwd"},
		{name: "windows separator", filename: `dir\passwd`},
		{name: "dot", filename: "."},
		{name: "dot dot", filename: ".."},
	}

	nCtx := contextx.New(context.Background())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := downloader.Download(nCtx, "http://example.com/file", DownloadOptions{
				Filename: tt.filename,
				Checksum: Checksum{Algorithm: ChecksumAlgorithmMD5, Value: "d41d8cd98f00b204e9800998ecf8427e"},
			})
			if err != nil {
				if !errors.Is(err, ErrDownloadFailed) {
					t.Fatalf("Download error = %v, want ErrDownloadFailed", err)
				}

				return
			}

			t.Fatal("Download returned nil error for unsafe filename")
		})
	}
}

func TestValidateDownloadFilename(t *testing.T) {
	t.Parallel()

	filename, err := validateDownloadFilename("agent.tar.gz")
	if err != nil {
		t.Fatalf("validateDownloadFilename: %v", err)
	}

	if filename != "agent.tar.gz" {
		t.Fatalf("filename = %q, want agent.tar.gz", filename)
	}
}

func TestValidateDownloadURLRejectsIPv6Zone(t *testing.T) {
	t.Parallel()

	_, err := validateDownloadURL("https://[fe80::1%25eth0]/agent.tgz", nil, nil)
	if err != nil {
		if !strings.Contains(err.Error(), "IPv6 zones") {
			t.Fatalf("validateDownloadURL error = %v, want IPv6 zone error", err)
		}

		return
	}

	t.Fatal("validateDownloadURL returned nil error for IPv6 zone")
}

func TestValidateDialIPPolicy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ip      string
		wantErr bool
	}{
		{name: "public IP allowed", ip: "93.184.216.34", wantErr: false},
		{name: "loopback v4 allowed", ip: "127.0.0.1", wantErr: false},
		{name: "loopback v6 allowed", ip: "::1", wantErr: false},
		{name: "ipv4-mapped loopback allowed", ip: "::ffff:127.0.0.1", wantErr: false},
		{name: "private rfc1918 10/8 allowed", ip: "10.0.0.1", wantErr: false},
		{name: "private rfc1918 172.16/12 allowed", ip: "172.16.0.1", wantErr: false},
		{name: "private rfc1918 192.168/16 allowed", ip: "192.168.1.10", wantErr: false},
		{name: "private ula fc00::/7 allowed", ip: "fd00::1", wantErr: false},
		{name: "cgnat 100.64/10 allowed", ip: "100.64.0.1", wantErr: false},
		{name: "cloud metadata rejected", ip: "169.254.169.254", wantErr: true},
		{name: "ipv4-mapped cloud metadata rejected", ip: "::ffff:169.254.169.254", wantErr: true},
		{name: "ipv6 link-local rejected", ip: "fe80::1", wantErr: true},
		{name: "ipv6 link-local zone rejected", ip: "fe80::1%eth0", wantErr: true},
		{name: "link-local multicast rejected", ip: "224.0.0.1", wantErr: true},
		{name: "multicast rejected", ip: "239.0.0.1", wantErr: true},
		{name: "broadcast rejected", ip: "255.255.255.255", wantErr: true},
		{name: "unspecified v4 rejected", ip: "0.0.0.0", wantErr: true},
		{name: "unspecified v6 rejected", ip: "::", wantErr: true},
		{name: "this-network 0/8 rejected", ip: "0.1.2.3", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDialIP(netip.MustParseAddr(tt.ip))
			if tt.wantErr {
				if err != nil {
					return
				}
				t.Fatalf("validateDialIP(%s) returned nil, want error", tt.ip)
			}
			if err != nil {
				t.Fatalf("validateDialIP(%s) returned unexpected error: %v", tt.ip, err)
			}
		})
	}
}

func TestDownloadBlocksLinkLocalMetadataAndDNSRebinding(t *testing.T) {
	t.Parallel()

	content := []byte("package payload")
	var hit atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		hit.Store(true)
		_, _ = rw.Write(content)
	}))
	defer server.Close()

	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("url.Parse: %v", err)
	}

	dl, err := New(config.Downloader{
		TraceService: config.TraceService{TraceServiceName: "downloader-test"},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	nCtx := contextx.New(context.Background())
	opts := DownloadOptions{
		Filename: "agent.tgz",
		Checksum: Checksum{
			Algorithm: ChecksumAlgorithmMD5,
			Value:     fmt.Sprintf("%x", md5.Sum(content)),
		},
	}

	if _, err = dl.Download(nCtx, "http://169.254.169.254/latest/meta-data", opts); err != nil {
		if !errors.Is(err, ErrDownloadFailed) {
			t.Fatalf("Download metadata error = %v, want ErrDownloadFailed", err)
		}
	} else {
		t.Fatal("Download succeeded for cloud metadata address")
	}

	concrete, ok := dl.(*client)
	if !ok {
		t.Fatalf("unexpected downloader type %T", dl)
	}
	concrete.lookupNetIP = func(_ context.Context, _, _ string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("169.254.169.254")}, nil
	}

	rebindURL := fmt.Sprintf("http://rebind.example.com:%s/pkg.tgz", serverURL.Port())
	if _, err = dl.Download(nCtx, rebindURL, opts); err != nil {
		if !errors.Is(err, ErrDownloadFailed) {
			t.Fatalf("Download DNS rebind error = %v, want ErrDownloadFailed", err)
		}
	} else {
		t.Fatal("Download succeeded when DNS resolved to link-local metadata IP")
	}

	if hit.Load() {
		t.Fatal("local server should not have been contacted")
	}

	concrete.lookupNetIP = func(_ context.Context, _, _ string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}

	internalURL := fmt.Sprintf("http://internal.bkrepo.local:%s/pkg.tgz", serverURL.Port())
	file, err := dl.Download(nCtx, internalURL, opts)
	if err != nil {
		t.Fatalf("Download resolved loopback with empty allowHosts: %v", err)
	}
	reader, err := file.Content(nCtx)
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	_ = reader.Close()
}

func TestDownloadEnvProxyDisabledByDefault(t *testing.T) {
	t.Parallel()

	content := []byte("direct payload")
	var directHit atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		directHit.Store(true)
		_, _ = rw.Write(content)
	}))
	defer server.Close()

	dl, err := New(config.Downloader{
		TraceService: config.TraceService{TraceServiceName: "downloader-test"},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	concrete, ok := dl.(*client)
	if !ok {
		t.Fatalf("unexpected downloader type %T", dl)
	}
	var proxyCalled atomic.Bool
	concrete.proxyFromEnv = func(_ *http.Request) (*url.URL, error) {
		proxyCalled.Store(true)
		return url.Parse("http://127.0.0.1:1")
	}

	nCtx := contextx.New(context.Background())
	file, err := dl.Download(nCtx, server.URL+"/agent.tgz", DownloadOptions{
		Filename: "agent.tgz",
		Checksum: Checksum{
			Algorithm: ChecksumAlgorithmMD5,
			Value:     fmt.Sprintf("%x", md5.Sum(content)),
		},
	})
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	reader, err := file.Content(nCtx)
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	_ = reader.Close()

	if proxyCalled.Load() {
		t.Fatal("proxyFromEnv should not be called when UseEnvProxy is false")
	}
	if !directHit.Load() {
		t.Fatal("expected direct request to reach server")
	}
}

func TestDownloadUseEnvProxy(t *testing.T) {
	t.Parallel()

	t.Run("routes matched request via proxy", func(t *testing.T) {
		t.Parallel()

		content := []byte("proxied payload")
		var proxiedHost atomic.Value
		proxyServer := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			proxiedHost.Store(req.Host)
			_, _ = rw.Write(content)
		}))
		defer proxyServer.Close()

		proxyURL, err := url.Parse(proxyServer.URL)
		if err != nil {
			t.Fatalf("url.Parse: %v", err)
		}

		dl, err := New(config.Downloader{
			UseEnvProxy:  true,
			TraceService: config.TraceService{TraceServiceName: "downloader-test"},
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		concrete, ok := dl.(*client)
		if !ok {
			t.Fatalf("unexpected downloader type %T", dl)
		}
		concrete.proxyFromEnv = func(_ *http.Request) (*url.URL, error) {
			return proxyURL, nil
		}

		nCtx := contextx.New(context.Background())
		file, err := dl.Download(nCtx, "http://remote.example.com/pkg.tgz", DownloadOptions{
			Filename: "pkg.tgz",
			Checksum: Checksum{
				Algorithm: ChecksumAlgorithmMD5,
				Value:     fmt.Sprintf("%x", md5.Sum(content)),
			},
		})
		if err != nil {
			t.Fatalf("Download via proxy: %v", err)
		}

		reader, err := file.Content(nCtx)
		if err != nil {
			t.Fatalf("Content: %v", err)
		}
		defer func() {
			_ = reader.Close()
		}()

		got, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		if string(got) != string(content) {
			t.Fatalf("content = %q, want %q", string(got), string(content))
		}
		gotHost, _ := proxiedHost.Load().(string)
		if gotHost != "remote.example.com" {
			t.Fatalf("proxiedHost = %q, want remote.example.com", gotHost)
		}
	})

	t.Run("direct fallback still blocks metadata address", func(t *testing.T) {
		t.Parallel()

		dl, err := New(config.Downloader{
			UseEnvProxy:  true,
			TraceService: config.TraceService{TraceServiceName: "downloader-test"},
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		concrete, ok := dl.(*client)
		if !ok {
			t.Fatalf("unexpected downloader type %T", dl)
		}
		var proxyCalled atomic.Bool
		concrete.proxyFromEnv = func(_ *http.Request) (*url.URL, error) {
			proxyCalled.Store(true)
			return nil, nil
		}
		concrete.lookupNetIP = func(_ context.Context, _, _ string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("169.254.169.254")}, nil
		}

		nCtx := contextx.New(context.Background())
		_, err = dl.Download(nCtx, "http://rebind.example.com/latest/meta-data", DownloadOptions{
			Filename: "meta.txt",
			Checksum: Checksum{Algorithm: ChecksumAlgorithmMD5, Value: "d41d8cd98f00b204e9800998ecf8427e"},
		})
		if err != nil {
			if !errors.Is(err, ErrDownloadFailed) {
				t.Fatalf("Download metadata error = %v, want ErrDownloadFailed", err)
			}
			if !proxyCalled.Load() {
				t.Fatal("proxyFromEnv was not called on direct fallback path")
			}
			if !strings.Contains(err.Error(), "download host") || !strings.Contains(err.Error(), "link-local") {
				t.Fatalf("Download metadata error = %v, want download host link-local error", err)
			}

			return
		}

		t.Fatal("Download succeeded for direct fallback resolving to cloud metadata address")
	})

	t.Run("rejects proxy resolving to metadata address", func(t *testing.T) {
		t.Parallel()

		dl, err := New(config.Downloader{
			UseEnvProxy:  true,
			TraceService: config.TraceService{TraceServiceName: "downloader-test"},
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		concrete, ok := dl.(*client)
		if !ok {
			t.Fatalf("unexpected downloader type %T", dl)
		}
		concrete.proxyFromEnv = func(_ *http.Request) (*url.URL, error) {
			return url.Parse("http://proxy.example.com:8080")
		}
		var resolvedHost atomic.Value
		concrete.lookupNetIP = func(_ context.Context, _, host string) ([]netip.Addr, error) {
			resolvedHost.Store(host)
			return []netip.Addr{netip.MustParseAddr("169.254.169.254")}, nil
		}

		nCtx := contextx.New(context.Background())
		_, err = dl.Download(nCtx, "http://remote.example.com/pkg.tgz", DownloadOptions{
			Filename: "pkg.tgz",
			Checksum: Checksum{Algorithm: ChecksumAlgorithmMD5, Value: "d41d8cd98f00b204e9800998ecf8427e"},
		})
		if err != nil {
			if !errors.Is(err, ErrDownloadFailed) {
				t.Fatalf("Download metadata proxy error = %v, want ErrDownloadFailed", err)
			}
			gotResolvedHost, _ := resolvedHost.Load().(string)
			if gotResolvedHost != "proxy.example.com" {
				t.Fatalf("resolved proxy host = %q, want proxy.example.com", gotResolvedHost)
			}
			if !strings.Contains(err.Error(), "proxy host") || !strings.Contains(err.Error(), "link-local") {
				t.Fatalf("Download metadata proxy error = %v, want proxy host link-local error", err)
			}

			return
		}

		t.Fatal("Download succeeded through proxy resolving to link-local metadata IP")
	})

	t.Run("rejects literal metadata proxy address", func(t *testing.T) {
		t.Parallel()

		dl, err := New(config.Downloader{
			UseEnvProxy:  true,
			TraceService: config.TraceService{TraceServiceName: "downloader-test"},
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		concrete, ok := dl.(*client)
		if !ok {
			t.Fatalf("unexpected downloader type %T", dl)
		}
		concrete.proxyFromEnv = func(_ *http.Request) (*url.URL, error) {
			return url.Parse("http://169.254.169.254:8080")
		}

		nCtx := contextx.New(context.Background())
		_, err = dl.Download(nCtx, "http://remote.example.com/pkg.tgz", DownloadOptions{
			Filename: "pkg.tgz",
			Checksum: Checksum{Algorithm: ChecksumAlgorithmMD5, Value: "d41d8cd98f00b204e9800998ecf8427e"},
		})
		if err != nil {
			if !errors.Is(err, ErrDownloadFailed) {
				t.Fatalf("Download literal metadata proxy error = %v, want ErrDownloadFailed", err)
			}
			if !strings.Contains(err.Error(), "proxy host") || !strings.Contains(err.Error(), "link-local") {
				t.Fatalf("Download literal metadata proxy error = %v, want proxy host link-local error", err)
			}

			return
		}

		t.Fatal("Download succeeded through literal link-local metadata proxy")
	})

	t.Run("rejects proxy URL with empty host", func(t *testing.T) {
		t.Parallel()

		dl, err := New(config.Downloader{
			UseEnvProxy:  true,
			TraceService: config.TraceService{TraceServiceName: "downloader-test"},
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		concrete, ok := dl.(*client)
		if !ok {
			t.Fatalf("unexpected downloader type %T", dl)
		}
		concrete.proxyFromEnv = func(_ *http.Request) (*url.URL, error) {
			return url.Parse("http:///proxy")
		}

		nCtx := contextx.New(context.Background())
		_, err = dl.Download(nCtx, "http://remote.example.com/pkg.tgz", DownloadOptions{
			Filename: "pkg.tgz",
			Checksum: Checksum{Algorithm: ChecksumAlgorithmMD5, Value: "d41d8cd98f00b204e9800998ecf8427e"},
		})
		if err != nil {
			if !errors.Is(err, ErrDownloadFailed) {
				t.Fatalf("Download empty proxy host error = %v, want ErrDownloadFailed", err)
			}
			if !strings.Contains(err.Error(), "proxy URL host is empty") {
				t.Fatalf("Download empty proxy host error = %v, want empty proxy URL host error", err)
			}

			return
		}

		t.Fatal("Download succeeded with empty proxy host")
	})

	t.Run("rejects proxy resolution error", func(t *testing.T) {
		t.Parallel()

		dl, err := New(config.Downloader{
			UseEnvProxy:  true,
			TraceService: config.TraceService{TraceServiceName: "downloader-test"},
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		concrete, ok := dl.(*client)
		if !ok {
			t.Fatalf("unexpected downloader type %T", dl)
		}
		concrete.proxyFromEnv = func(_ *http.Request) (*url.URL, error) {
			return nil, errors.New("invalid proxy URL")
		}

		nCtx := contextx.New(context.Background())
		_, err = dl.Download(nCtx, "http://remote.example.com/pkg.tgz", DownloadOptions{
			Filename: "pkg.tgz",
			Checksum: Checksum{Algorithm: ChecksumAlgorithmMD5, Value: "d41d8cd98f00b204e9800998ecf8427e"},
		})
		if err != nil {
			if !errors.Is(err, ErrDownloadFailed) {
				t.Fatalf("Download proxy error = %v, want ErrDownloadFailed", err)
			}

			return
		}

		t.Fatal("Download succeeded when proxy resolution failed")
	})
}
