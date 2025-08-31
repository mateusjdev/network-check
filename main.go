package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
)

type MessageQueue struct {
	messages []string
}

func (mq *MessageQueue) Notify(msg string) {
	mq.messages = append(mq.messages, msg)
	fmt.Println("🔔", msg)
}

func verificarEndereçosIp(mq *MessageQueue) []string {
	cmd := exec.Command("ip", "addr", "show")
	output, err := cmd.Output()
	if err != nil {
		mq.Notify("Erro ao executar comando 'ip addr show': " + err.Error())
		return []string{}
	}

	lines := strings.Split(string(output), "\n")
	var ips []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") {
			// Exemplo: inet 192.168.0.101/24 brd 192.168.0.255 scope global dynamic enp3s0
			fields := strings.Fields(line)
			if len(fields) > 1 {
				ip := strings.Split(fields[1], "/")[0]
				if !strings.HasPrefix(ip, "127.") { // Ignora loopback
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

func lerIpsAntigos(mq *MessageQueue) []string {
	filePath := "/tmp/ips_antigos.txt"
	file, err := os.Open(filePath)
	if err != nil {
		mq.Notify("Não foi possível ler os IPs antigos: " + err.Error())
		return []string{}
	}
	defer file.Close()

	var ips []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			ips = append(ips, line)
		}
	}

	if err := scanner.Err(); err != nil {
		mq.Notify("Erro ao ler o arquivo de IPs antigos: " + err.Error())
	}

	if len(ips) == 0 {
		mq.Notify("Não há IPs antigos no arquivo.")
	}

	return ips
}

func verificarDiferença(newIps, oldIps []string, mq *MessageQueue) {
	newSet := make(map[string]bool)
	oldSet := make(map[string]bool)

	for _, ip := range newIps {
		newSet[ip] = true
	}
	for _, ip := range oldIps {
		oldSet[ip] = true
	}

	if len(oldIps) == 0 && len(newIps) > 0 {
		mq.Notify("Antes não havia IPs, agora há.")
	} else if len(oldIps) > 0 && len(newIps) == 0 {
		mq.Notify("Antes havia IPs, agora não há.")
	} else {
		for ip := range newSet {
			if !oldSet[ip] {
				mq.Notify("Novo IP detectado: " + ip)
			}
		}
		for ip := range oldSet {
			if !newSet[ip] {
				mq.Notify("IP removido: " + ip)
			}
		}
	}
}

func verificarConexao(ips []string, mq *MessageQueue) {
	for _, ip := range ips {
		err := exec.Command("ping", "-c", "1", ip).Run()
		if err != nil {
			mq.Notify("IP não utilizável: " + ip)
		}
	}
}

func verificarDns(dnsList []string, ips []string, mq *MessageQueue) {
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

func main() {
	messageQueue := MessageQueue{}
	newIps := verificarEndereçosIp(&messageQueue)
	oldIps := lerIpsAntigos(&messageQueue)
	verificarDiferença(newIps, oldIps, &messageQueue)
	verificarConexao(newIps, &messageQueue)
	dnsList := []string{"google.com", "cloudflare.com"}
	verificarDns(dnsList, newIps, &messageQueue)
}
