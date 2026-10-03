// Capstone PoC: discover devices on the local network and manage them over SSH.

package main

import (
	"bufio"
	"encoding/binary"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)

// Ports probed to decide whether a host is "alive" and what it offers.
// Many phones/TVs/IoT devices close 22/80/443, so a wider list finds more hosts.
var probePorts = []int{22, 53, 80, 139, 443, 445, 554, 3389, 5353, 8000, 8080, 8443, 9100}

const (
	dialTimeout   = 800 * time.Millisecond // raise to 1-2s for slow Wi-Fi
	maxConcurrent = 128                    // global cap on simultaneous dials
)

// Interface name prefixes that are almost never the real LAN.
var virtualPrefixes = []string{
	"docker", "veth", "br-", "virbr", "vboxnet", "vmnet", "utun", "awdl",
	"llw", "bridge", "tun", "tap", "wg", "zt", "tailscale", "lo",
}

type Device struct {
	IP       string
	Hostname string
	Ports    []int
	HasSSH   bool
}

// ---------- Discovery ----------

func isVirtualName(name string) bool {
	n := strings.ToLower(name)
	for _, p := range virtualPrefixes {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// subnetFor builds the network containing ip. It uses the interface's real
// mask, but never scans anything larger than a /24 (keeps scans fast).
func subnetFor(ip net.IP, mask net.IPMask) *net.IPNet {
	ones, bits := 0, 0
	if mask != nil {
		ones, bits = mask.Size()
	}
	if bits != 32 || ones < 24 {
		mask = net.CIDRMask(24, 32)
	}
	return &net.IPNet{IP: ip.To4().Mask(mask), Mask: mask}
}

// maskOf finds the netmask of the local interface that owns ip.
func maskOf(ip net.IP) net.IPMask {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.Equal(ip) {
			return ipnet.Mask
		}
	}
	return nil
}

// detectSubnet finds the LAN to scan.
//  1. Ask the OS which local address it would use to reach the internet
//     (a UDP "dial" sends no packets but selects the correct interface).
//  2. Otherwise, fall back to the first up, non-virtual interface with IPv4.
func detectSubnet() (*net.IPNet, string, error) {
	if conn, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
		local := conn.LocalAddr().(*net.UDPAddr).IP.To4()
		conn.Close()
		if local != nil && !local.IsLoopback() {
			return subnetFor(local, maskOf(local)), "default route", nil
		}
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, "", err
	}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 || isVirtualName(ifc.Name) {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if ip4 := ipnet.IP.To4(); ip4 != nil && !ip4.IsLinkLocalUnicast() {
				return subnetFor(ip4, ipnet.Mask), "interface " + ifc.Name, nil
			}
		}
	}
	return nil, "", fmt.Errorf("no active IPv4 network interface found")
}

// hostsInCIDR lists every usable host address (no network/broadcast address).
func hostsInCIDR(n *net.IPNet) []string {
	ip := n.IP.To4()
	ones, bits := n.Mask.Size()
	if ip == nil || bits != 32 || ones > 30 {
		return nil
	}
	total := 1 << uint(32-ones)
	base := binary.BigEndian.Uint32(ip)
	out := make([]string, 0, total-2)
	for i := 1; i < total-1; i++ {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], base+uint32(i))
		out = append(out, net.IP(b[:]).String())
	}
	return out
}

// probe checks all ports on one host concurrently.
func probe(ip string, sem chan struct{}) *Device {
	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		open []int
	)
	for _, p := range probePorts {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			addr := net.JoinHostPort(ip, fmt.Sprint(p))
			conn, err := net.DialTimeout("tcp", addr, dialTimeout)
			if err == nil {
				conn.Close()
				mu.Lock()
				open = append(open, p)
				mu.Unlock()
			}
		}(p)
	}
	wg.Wait()

	if len(open) == 0 {
		return nil
	}
	sort.Ints(open)
	d := &Device{IP: ip, Ports: open, Hostname: "unknown"}
	for _, p := range open {
		if p == 22 {
			d.HasSSH = true
		}
	}
	if names, err := net.LookupAddr(ip); err == nil && len(names) > 0 {
		d.Hostname = strings.TrimSuffix(names[0], ".")
	}
	return d
}

func scanNetwork(subnetOverride string) ([]Device, error) {
	var (
		network *net.IPNet
		source  string
	)
	if subnetOverride != "" {
		_, n, err := net.ParseCIDR(subnetOverride)
		if err != nil {
			return nil, fmt.Errorf("invalid -subnet value: %w", err)
		}
		network, source = n, "-subnet flag"
	} else {
		var err error
		network, source, err = detectSubnet()
		if err != nil {
			return nil, err
		}
	}

	hosts := hostsInCIDR(network)
	if len(hosts) == 0 {
		return nil, fmt.Errorf("subnet %s has no scannable hosts (use a /30 or larger network)", network)
	}
	fmt.Printf("Scanning %s (%d hosts, from %s) ...\n", network, len(hosts), source)

	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		found []Device
		sem   = make(chan struct{}, maxConcurrent)
	)
	for _, ip := range hosts {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			if d := probe(ip, sem); d != nil {
				mu.Lock()
				found = append(found, *d)
				mu.Unlock()
			}
		}(ip)
	}
	wg.Wait()

	sort.Slice(found, func(i, j int) bool {
		a := binary.BigEndian.Uint32(net.ParseIP(found[i].IP).To4())
		b := binary.BigEndian.Uint32(net.ParseIP(found[j].IP).To4())
		return a < b
	})
	return found, nil
}

func printDevices(devs []Device) {
	fmt.Println("\n #  IP               Hostname                  SSH  Open ports")
	fmt.Println("--- ---------------- ------------------------- ---- ----------")
	for i, d := range devs {
		sshStr := "no"
		if d.HasSSH {
			sshStr = "yes"
		}
		fmt.Printf("%2d  %-16s %-25s %-4s %v\n", i+1, d.IP, d.Hostname, sshStr, d.Ports)
	}
	fmt.Println()
}

// ---------- SSH management ----------

func prompt(reader *bufio.Reader, label string) string {
	fmt.Print(label)
	s, _ := reader.ReadString('\n')
	return strings.TrimSpace(s)
}

func connectSSH(ip string, reader *bufio.Reader) (*ssh.Client, error) {
	user := prompt(reader, "SSH username: ")
	fmt.Print("SSH password: ")
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return nil, err
	}

	cfg := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{ssh.Password(string(pw))},
		// PoC only: skips host key verification. Use known_hosts in a real build.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	return ssh.Dial("tcp", net.JoinHostPort(ip, "22"), cfg)
}

// runCommands lets the user run one-off commands (each in a fresh session).
func runCommands(client *ssh.Client, reader *bufio.Reader) {
	fmt.Println("Enter commands to run on the device ('exit' to go back).")
	for {
		cmd := prompt(reader, "remote> ")
		if cmd == "exit" {
			return
		}
		if cmd == "" {
			continue
		}
		sess, err := client.NewSession()
		if err != nil {
			fmt.Println("session error:", err)
			return
		}
		out, err := sess.CombinedOutput(cmd)
		sess.Close()
		fmt.Print(string(out))
		if err != nil {
			fmt.Println("(command error:", err, ")")
		}
	}
}

// interactiveShell hands the terminal over to a full remote shell.
func interactiveShell(client *ssh.Client) error {
	sess, err := client.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()

	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer term.Restore(fd, oldState)

	w, h, _ := term.GetSize(fd)
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
	if err := sess.RequestPty("xterm-256color", h, w, modes); err != nil {
		return err
	}
	sess.Stdin, sess.Stdout, sess.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := sess.Shell(); err != nil {
		return err
	}
	return sess.Wait()
}

func manageDevice(d Device, reader *bufio.Reader) {
	if !d.HasSSH {
		fmt.Println("That device does not have port 22 open.")
		return
	}
	fmt.Printf("Connecting to %s (%s)...\n", d.IP, d.Hostname)
	client, err := connectSSH(d.IP, reader)
	if err != nil {
		fmt.Println("Connection failed:", err)
		return
	}
	defer client.Close()
	fmt.Println("Connected.")

	for {
		fmt.Println("\n1) Run commands   2) Interactive shell   3) Disconnect")
		switch prompt(reader, "> ") {
		case "1":
			runCommands(client, reader)
		case "2":
			if err := interactiveShell(client); err != nil {
				fmt.Println("shell error:", err)
			}
		case "3":
			return
		}
	}
}

// ---------- Main menu ----------

func main() {
	subnetFlag := flag.String("subnet", "", "CIDR to scan instead of auto-detecting, e.g. 192.168.1.0/24")
	flag.Parse()

	reader := bufio.NewReader(os.Stdin)
	var devices []Device

	for {
		fmt.Println("\n=== Device Manager ===")
		fmt.Println("1) Scan for devices")
		fmt.Println("2) Connect to a device via SSH")
		fmt.Println("3) Quit")

		switch prompt(reader, "> ") {
		case "1":
			var err error
			devices, err = scanNetwork(*subnetFlag)
			if err != nil {
				fmt.Println("Scan failed:", err)
				continue
			}
			if len(devices) == 0 {
				fmt.Println("\nNo devices found. Check that the subnet above matches your router's network,")
				fmt.Println("or rerun with: go run . -subnet <your-lan>/24")
				continue
			}
			printDevices(devices)
		case "2":
			if len(devices) == 0 {
				fmt.Println("Run a scan first.")
				continue
			}
			printDevices(devices)
			var n int
			fmt.Sscan(prompt(reader, "Device number: "), &n)
			if n < 1 || n > len(devices) {
				fmt.Println("Invalid selection.")
				continue
			}
			manageDevice(devices[n-1], reader)
		case "3":
			return
		}
	}
}
