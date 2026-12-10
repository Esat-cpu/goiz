package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

type NetworkAddress struct {
	IP        string `json:"ip"`
	Interface string `json:"interface"`
	URL       string `json:"url"`
	Private   bool   `json:"private"`
	Virtual   bool   `json:"virtual"`
	score     int
}

type NetworkInfoResponse struct {
	Selected   *NetworkAddress  `json:"selected"`
	Candidates []NetworkAddress `json:"candidates"`
	Configured bool             `json:"configured"`
}

func joinURL(ip string, port int) string {
	if port <= 0 {
		port = 8080
	}
	host := net.JoinHostPort(ip, strconv.Itoa(port))
	return fmt.Sprintf("http://%s/", host)
}

func parseValidLocalIPv4(raw string) (net.IP, bool) {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return nil, false
	}

	ip4 := ip.To4()
	if ip4 == nil {
		return nil, false
	}

	if !ip4.IsGlobalUnicast() ||
		ip4.IsLoopback() ||
		ip4.IsLinkLocalUnicast() ||
		ip4.IsMulticast() ||
		ip4.IsUnspecified() {
		return nil, false
	}

	return ip4, true
}

func isVirtualOrVPN(iface net.Interface, ip4 net.IP) bool {
	if iface.Flags&net.FlagPointToPoint != 0 {
		return true
	}

	// VirtualBox Host-Only default subnet (192.168.56.0/24)
	if ip4[0] == 192 && ip4[1] == 168 && ip4[2] == 56 {
		return true
	}

	lower := strings.ToLower(iface.Name)
	virtualKeywords := []string{
		"vbox",
		"virtualbox",
		"vmware",
		"vmnet",
		"hyper-v",
		"vethernet",
		"wsl",
		"docker",
		"br-",
		"virbr",
		"tun",
		"tap",
		"wg",
		"tailscale",
		"zerotier",
		"utun",
		"hamachi",
		"vpn",
		"loopback",
		"teredo",
		"isatap",
		"6to4",
		"cni",
		"flannel",
		"calico",
		"podman",
	}

	for _, kw := range virtualKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}

	return false
}

func scoreAddress(ip4 net.IP, ifaceName string, virtual bool) int {
	score := 0

	if ip4.IsPrivate() {
		score += 100
		switch {
		case ip4[0] == 192 && ip4[1] == 168:
			score += 30
		case ip4[0] == 10:
			score += 20
		case ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31:
			score += 10
		}
	}

	if virtual {
		score -= 80
	}

	lower := strings.ToLower(ifaceName)
	switch {
	case strings.Contains(lower, "wi-fi"),
		strings.Contains(lower, "wifi"),
		strings.HasPrefix(lower, "wlan"),
		strings.HasPrefix(lower, "wlp"),
		strings.HasPrefix(lower, "wlo"),
		strings.HasPrefix(lower, "wls"),
		strings.HasPrefix(lower, "wlx"):
		score += 25
	case strings.Contains(lower, "ethernet"),
		strings.HasPrefix(lower, "eth"),
		strings.HasPrefix(lower, "enp"),
		strings.HasPrefix(lower, "eno"),
		strings.HasPrefix(lower, "ens"),
		lower == "en0":
		score += 20
	}

	return score
}

func detectLocalAddresses(port int, configuredIP string) NetworkInfoResponse {
	ifaces, err := net.Interfaces()
	if err != nil {
		log.Println("Failed to list network interfaces:", err)
	}

	byIP := make(map[string]NetworkAddress)

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var rawIP net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				rawIP = v.IP
			case *net.IPAddr:
				rawIP = v.IP
			}

			if rawIP == nil {
				continue
			}

			ip4, ok := parseValidLocalIPv4(rawIP.String())
			if !ok {
				continue
			}

			ipStr := ip4.String()
			virtual := isVirtualOrVPN(iface, ip4)
			candidate := NetworkAddress{
				IP:        ipStr,
				Interface: iface.Name,
				URL:       joinURL(ipStr, port),
				Private:   ip4.IsPrivate(),
				Virtual:   virtual,
				score:     scoreAddress(ip4, iface.Name, virtual),
			}

			if existing, exists := byIP[ipStr]; !exists || candidate.score > existing.score {
				byIP[ipStr] = candidate
			}
		}
	}

	candidates := make([]NetworkAddress, 0, len(byIP))
	for _, c := range byIP {
		candidates = append(candidates, c)
	}

	slices.SortFunc(candidates, func(a, b NetworkAddress) int {
		if a.score != b.score {
			return b.score - a.score
		}
		return strings.Compare(a.IP, b.IP)
	})

	if ip4, ok := parseValidLocalIPv4(configuredIP); ok {
		ipStr := ip4.String()
		var selected NetworkAddress
		found := false
		for _, c := range candidates {
			if c.IP == ipStr {
				selected = c
				found = true
				break
			}
		}
		if !found {
			selected = NetworkAddress{
				IP:        ipStr,
				Interface: "configured",
				URL:       joinURL(ipStr, port),
				Private:   ip4.IsPrivate(),
			}
			candidates = append([]NetworkAddress{selected}, candidates...)
		}
		return NetworkInfoResponse{
			Selected:   &selected,
			Candidates: candidates,
			Configured: true,
		}
	}

	var selected *NetworkAddress
	if len(candidates) > 0 {
		first := candidates[0]
		selected = &first
	}

	return NetworkInfoResponse{
		Selected:   selected,
		Candidates: candidates,
		Configured: false,
	}
}

func (a *App) NetworkInfo() NetworkInfoResponse {
	port := a.port
	if port <= 0 {
		port = 8080
	}
	return detectLocalAddresses(port, a.configuredIP)
}

func (a *App) handleAdminNetwork(w http.ResponseWriter, r *http.Request) {
	if !a.IsAdmin(r) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	info := a.NetworkInfo()

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(info)
}

func (a *App) handleAdminQR(w http.ResponseWriter, r *http.Request) {
	if !a.IsAdmin(r) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	info := a.NetworkInfo()
	requestedIP := strings.TrimSpace(r.URL.Query().Get("ip"))

	var targetIP string
	if requestedIP != "" {
		for _, c := range info.Candidates {
			if c.IP == requestedIP {
				targetIP = c.IP
				break
			}
		}
		if targetIP == "" {
			http.Error(w, "Geçersiz veya yerel ağda bulunmayan IP adresi", http.StatusBadRequest)
			return
		}
	} else {
		if info.Selected == nil {
			http.Error(w, "Yerel ağ IP adresi bulunamadı", http.StatusServiceUnavailable)
			return
		}
		targetIP = info.Selected.IP
	}

	port := a.port
	if port <= 0 {
		port = 8080
	}

	pngBytes, err := qrcode.Encode(joinURL(targetIP, port), qrcode.Medium, 256)
	if err != nil {
		log.Println("QR code generation error:", err)
		http.Error(w, "QR kodu oluşturulamadı", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "image/png")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pngBytes)
}
