package main

import (
	"fmt"
	"net"
	"os/exec"
)

type MessageQueue struct {
	messages []string
}

func (mq *MessageQueue) Notify(msg string) {
	mq.messages = append(mq.messages, msg)
	fmt.Println("🔔", msg)
}

func verificarEndereçosIp(mq *MessageQueue) []string {
	// Simula leitura de IPs novos
	newIps := []string{"192.168.0.1", "8.8.8.8"}
	if len(newIps) == 0 {
		mq.Notify("Nenhum IP novo encontrado.")
	}
	return newIps
}

func lerIpsAntigos(mq *MessageQueue) []string {
	// Simula leitura de IPs antigos
	oldIps := []string{"192.168.0.1"}
	if len(oldIps) == 0 {
		mq.Notify("Não há IPs antigos.")
	}
	return oldIps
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
