package internal

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
)

func isNonLoopbackOrLinkLocal(ipStr string) bool {
	ip := net.ParseIP(ipStr)

	if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return false
	}

	return true
}

func LerInterfacePadrao() (string, error) {
	var cmd *exec.Cmd = exec.Command("ip", "route", "show", "default")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	iface := strings.Split(string(output), " ")[4]
	return iface, nil
}

func VerificarInterfaceValida(iface string) error {
	var cmd *exec.Cmd = exec.Command("ip", "link", "show", string(iface))
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("interface %s não funcional", iface)
	}
	return nil
}

func VerificarEnderecosIface(mq *MessageQueue, iface string) []string {
	cmd := exec.Command("ip", "addr", "show", iface)
	output, err := cmd.Output()
	if err != nil {
		mq.Notify("Erro ao executar comando 'ip addr show': " + err.Error())
		return []string{}
	}

	lines := strings.Split(string(output), "\n")
	var ips []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet") {
			// Exemplo: inet 192.168.0.101/24 brd 192.168.0.255 scope global dynamic enp3s0
			fields := strings.Fields(line)
			if len(fields) > 1 {
				ip := strings.Split(fields[1], "/")[0]
				if isNonLoopbackOrLinkLocal(ip) {
					ips = append(ips, ip)
				}
			}
		}
	}

	if len(ips) == 0 {
		mq.Notify("Nenhum IP encontrado nas interfaces Ethernet.")
	} else {
		mq.Notify(fmt.Sprintf("IPs encontrados: %v", ips))
	}

	return ips
}

type IpVersion int

const (
	IP_v4 IpVersion = iota + 4
	IP_vINVALID
	IP_v6
)

func VerificarVersaoIp(ip string) IpVersion {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return IP_vINVALID
	}
	if parsedIP.To4() != nil {
		return IP_v4
	}
	return IP_v6
}

// TODO: async
func VerificarConexaoIps(ips []string, destDomainNames []string, mq *MessageQueue) {
	// TODO: loop through destDomainNames
	for _, ip := range ips {
		var cmd *exec.Cmd
		switch VerificarVersaoIp(ip) {
		case IP_v4:
			cmd = exec.Command("ping", "-I", ip, "-4", "-c", "1", "-W", "2", destDomainNames[0])
		case IP_v6:
			cmd = exec.Command("ping", "-I", ip, "-6", "-c", "1", "-W", "2", destDomainNames[0])
		}
		err := cmd.Run()
		if err != nil {
			mq.Notify("IP não utilizável: " + ip)
		}
	}
}

func ConferirDns(dnsList []string, ips []string, mq *MessageQueue) {
	if len(dnsList) == 0 {
		mq.Notify("Sem domínios para verificar.")
	}

	ipSet := make(map[string]bool)
	for _, ip := range ips {
		ipSet[ip] = true
	}

	for _, dns := range dnsList {
		addrs, err := net.LookupHost(dns)
		if err != nil {
			mq.Notify("Erro ao resolver DNS: " + dns)
			continue
		}
		match := false
		for _, addr := range addrs {
			if ipSet[addr] {
				match = true
				break
			}
		}
		if match {
			mq.Notify("DNS " + dns + " confere com IPs novos.")
		} else {
			mq.Notify("DNS " + dns + " não confere com IPs novos.")
		}
	}
}
