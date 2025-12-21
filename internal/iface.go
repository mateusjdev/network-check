package internal

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"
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
	ifaceDescription := strings.Split(string(output), " ")
	if len(ifaceDescription) < 5 {
		return "", errors.New("não foi possível ler a interface padrão")
	}
	return ifaceDescription[4], nil
}

func VerificarInterfaceValida(iface string) error {
	var cmd *exec.Cmd = exec.Command("ip", "link", "show", string(iface))
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("interface %s não funcional", iface)
	}
	return nil
}

func VerificarEnderecosIface(iface string) []string {
	cmd := exec.Command("ip", "addr", "show", iface)
	output, err := cmd.Output()
	if err != nil {
		Error("Erro ao executar comando 'ip addr show': " + err.Error())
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
		Info("Nenhum IP encontrado nas interfaces Ethernet.")
	} else {
		Info(fmt.Sprintf("IPs encontrados: %v", ips))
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

func testarIp(ip string, domainName string) {
	var cmd *exec.Cmd
	switch VerificarVersaoIp(ip) {
	case IP_v4:
		cmd = exec.Command("ping", "-I", ip, "-4", "-c", "1", "-W", "2", domainName)
	case IP_v6:
		cmd = exec.Command("ping", "-I", ip, "-6", "-c", "1", "-W", "2", domainName)
	}
	err := cmd.Run()
	if err != nil {
		// TODO: Add chanel here
		InfoNoDispatch("IP não utilizável: " + ip)
	}
}

// TODO: Add retries
// TODO: loop through destDomainNames
func VerificarConexaoIps(ips []string, destDomainNames []string) {
	Info(fmt.Sprintf("Testando conexão com os %d IPs.", len(ips)))
	const maxConcurrency = 8

	semaphore := make(chan struct{}, maxConcurrency)
	wg := &sync.WaitGroup{}

	for _, ip := range ips {
		semaphore <- struct{}{} // Acquire a slot
		wg.Add(1)
		go func() {
			testarIp(ip, destDomainNames[0])
			wg.Done()
			<-semaphore
		}()
	}
	wg.Wait()
	Dispatch()
}

func ConferirDns(dnsList []string, ips []string) error {
	if len(dnsList) == 0 {
		Info("Sem domínios para verificar.")
		return nil
	}

	ipSet := make(map[string]bool)
	for _, ip := range ips {
		ipSet[ip] = true
	}

	for _, dns := range dnsList {
		addrs, err := net.LookupHost(dns)
		if err != nil {
			Error("Erro ao resolver DNS: " + dns)
			return err
		}
		match := false
		for _, addr := range addrs {
			if ipSet[addr] {
				match = true
				break
			}
		}
		if match {
			Info("DNS " + dns + " confere com IPs novos.")
		} else {
			Alert("DNS " + dns + " não confere com IPs novos.")
		}
	}
	return nil
}
