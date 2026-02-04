package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	Version   = "0.1.0"
	BuildTime = "unknown"

	cfgFile = flag.String("config", "/etc/config/nat-path-proxy", "UCI config file")
	version = flag.Bool("version", false, "Show version info")
	debug   = flag.Bool("debug", false, "Enable debug logging")

	logger *log.Logger
)

type Config struct {
	ListenPort   string
	ListenScheme string
	CertFile     string
	KeyFile      string
	HostMap      map[string]string
	Timeout      time.Duration
}

func initLogger() {
	logFile, err := os.OpenFile("/var/log/nat-path-proxy.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		logger = log.New(os.Stdout, "[NAT-PROXY] ", log.LstdFlags|log.Lmicroseconds)
		return
	}
	multiWriter := io.MultiWriter(os.Stdout, logFile)
	logger = log.New(multiWriter, "[NAT-PROXY] ", log.LstdFlags|log.Lmicroseconds)
}

func parseUCIConfig(path string) (*Config, error) {
	logger.Printf("[INFO] Loading config: %s", path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		ListenPort:   "8080",
		ListenScheme: "http",
		CertFile:     "/etc/nat-path-proxy/cert.pem",
		KeyFile:      "/etc/nat-path-proxy/key.pem",
		HostMap:      make(map[string]string),
		Timeout:      30 * time.Second,
	}

	lines := strings.Split(string(data), "\n")
	var curSection, curHostname string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "config ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				curSection = strings.Trim(parts[1], "'\"")
			}
			continue
		}
		if strings.HasPrefix(line, "option ") {
			fields := strings.Fields(line)
			if len(fields) < 3 {
				continue
			}
			key := strings.Trim(fields[1], "'\"")
			val := strings.Trim(strings.Join(fields[2:], " "), "'\"")

			if curSection == "settings" {
				switch key {
				case "listen_port":
					cfg.ListenPort = val
				case "listen_scheme":
					cfg.ListenScheme = val
				case "cert_file":
					cfg.CertFile = val
				case "key_file":
					cfg.KeyFile = val
				case "timeout":
					if s, err := strconv.Atoi(val); err == nil {
						cfg.Timeout = time.Duration(s) * time.Second
					}
				}
			} else if curSection == "map" {
				if key == "hostname" {
					curHostname = val
				} else if key == "ip" && curHostname != "" {
					cfg.HostMap[curHostname] = val
					logger.Printf("[INFO] Map: %s -> %s", curHostname, val)
					curHostname = ""
				}
			}
		}
	}
	return cfg, nil
}

var pathRE = regexp.MustCompile(`^/([^/]+)-(\d+)(/.*)?$`)

func backendFromPath(path string, hostMap map[string]string) (host, port, newPath string, err error) {
	m := pathRE.FindStringSubmatch(path)
	if m == nil {
		return "", "", "", fmt.Errorf("invalid path format")
	}

	hostPart := m[1]
	portPart := m[2]
	rest := m[3]
	if rest == "" {
		rest = "/"
	}

	if ip := net.ParseIP(hostPart); ip != nil {
		host = hostPart
	} else {
		if ip, found := hostMap[hostPart]; found {
			host = ip
		} else {
			host = hostPart
		}
	}

	if *debug {
		logger.Printf("[DEBUG] Route: Host=%s, Port=%s, Path=%s", host, portPart, rest)
	}

	return host, portPart, rest, nil
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		logger.Printf("[INFO] Request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		if r.Header.Get("Upgrade") != "" {
			logger.Printf("[INFO] WebSocket upgrade request: %s", r.Header.Get("Upgrade"))
		}
		next.ServeHTTP(w, r)
		logger.Printf("[DEBUG] Request done (took %v)", time.Since(start))
	})
}

func main() {
	flag.Parse()

	initLogger()

	if *version {
		fmt.Printf("nat-path-proxy version: %s\n", Version)
		os.Exit(0)
	}

	cfg, err := parseUCIConfig(*cfgFile)
	if err != nil {
		logger.Fatalf("[FATAL] Config error: %v", err)
	}

	director := func(req *http.Request) {
		host, port, newPath, err := backendFromPath(req.URL.Path, cfg.HostMap)
		if err != nil {
			logger.Printf("[WARN] Parse path failed: %s", req.URL.Path)
			return
		}

		target, _ := url.Parse(fmt.Sprintf("http://%s:%s%s", host, port, newPath))
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.URL.Path = target.Path
		req.RequestURI = ""

		if clientIP, _, e := net.SplitHostPort(req.RemoteAddr); e == nil {
			req.Header.Set("X-Forwarded-For", clientIP)
			req.Header.Set("X-Real-IP", clientIP)
		}
	}

	rp := &httputil.ReverseProxy{
		Director: director,
		Transport: &http.Transport{
			ResponseHeaderTimeout: cfg.Timeout,
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Printf("[ERROR] Proxy error: %v", err)
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
		},
	}

	addr := ":" + cfg.ListenPort
	logger.Printf("[INFO] Starting server on %s://%s", cfg.ListenScheme, addr)

	handler := loggingMiddleware(rp)

	if cfg.ListenScheme == "https" {
		if err := http.ListenAndServeTLS(addr, cfg.CertFile, cfg.KeyFile, handler); err != nil {
			logger.Fatalf("[FATAL] HTTPS server failed: %v", err)
		}
	} else {
		if err := http.ListenAndServe(addr, handler); err != nil {
			logger.Fatalf("[FATAL] HTTP server failed: %v", err)
		}
	}
}
