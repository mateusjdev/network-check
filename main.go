package main

import (
	"fmt"
	"net"
	"os/exec"
	"strings"

	"github.com/spf13/viper"
)

type IpVersion int

const (
	IP_v4 IpVersion = iota + 4
	IP_vINVALID
	IP_v6
)

const (
	CFG_INTERFACE        = "interface"
	CFG_DEST_DOMAIN_NAME = "destinationDomainNames"
	CFG_DNS_LIST         = "dnsList"
)

type MessageQueue struct {
	messages []string
}

func (mq *MessageQueue) Dispatch() {
	for _, msg := range mq.messages {
		fmt.Println("🔔", msg)
	}
	mq.messages = nil
}

func (mq *MessageQueue) Notify(msg string) {
	mq.messages = append(mq.messages, msg)
	mq.Dispatch()
}

func isNonLoopbackOrLinkLocal(ipStr string) bool {
	ip := net.ParseIP(ipStr)

	if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return false
	}

	return true
}

func checkNewIpAddresses(mq *MessageQueue, interfaceName string) []string {
	cmd := exec.Command("ip", "addr", "show", interfaceName)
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

// TODO: mover para arquivo.go
func checkOldIpAddresses(mq *MessageQueue) []string {
	viperTmp := viper.New()
	viperTmp.AddConfigPath("/var/tmp/")
	viperTmp.SetConfigType("json")
	viperTmp.SetConfigName("network-check.tmp")
	if err := viperTmp.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			mq.Notify("O arquivo temporário não existe!")
		} else {
			panic(fmt.Errorf("fatal error config file: %w", err))
		}
	}

	ips := viperTmp.GetStringSlice("ips")

	if len(ips) == 0 {
		mq.Notify("Não há IPs antigos no arquivo.")
	}

	return ips
}

// TODO: mover para arquivo.go
func salvarIps(newIps []string) error {
	viperTmp := viper.New()
	viperTmp.AddConfigPath("/var/tmp/")
	viperTmp.SetConfigType("json")
	viperTmp.SetConfigName("network-check.tmp")
	viperTmp.Set("ips", newIps)
	if err := viperTmp.SafeWriteConfig(); err != nil {
		return err
	}
	// fmt.printf("Arquivo atualizado")
	return nil
}

func verificarDiferença(newIps, oldIps []string, mq *MessageQueue) bool {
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
		return true
	} else if len(oldIps) > 0 && len(newIps) == 0 {
		mq.Notify("Antes havia IPs, agora não há.")
		return true
	} else {
		var alteracoes = false
		for ip := range newSet {
			if !oldSet[ip] {
				mq.Notify("Novo IP detectado: " + ip)
				alteracoes = true
			}
		}
		for ip := range oldSet {
			if !newSet[ip] {
				mq.Notify("IP removido: " + ip)
				alteracoes = true
			}
		}
		if alteracoes {
			return true
		} else {
			return false
		}
	}
}

func checkIpVersion(ip string) IpVersion {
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
func checkIpConnection(ips []string, destDomainNames []string, mq *MessageQueue) {
	// TODO: loop through destDomainNames
	for _, ip := range ips {
		var cmd *exec.Cmd
		switch checkIpVersion(ip) {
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

func verificarDns(dnsList []string, ips []string, mq *MessageQueue) {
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

func checkIfaceExists(iface string) error {
	var cmd *exec.Cmd = exec.Command("ip", "link", "show", iface)
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("interface %s não funcional", iface)
	}
	return nil
}

func getDefaultInterface() (string, error) {
	var cmd *exec.Cmd = exec.Command("ip", "route", "show", "default")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	iface := strings.Split(string(output), " ")[4]
	return iface, nil
}

func main() {
	// TODO: Consider windows
	viperCfg := viper.New()
	viperCfg.SetConfigName("network-check")
	viperCfg.SetConfigType("toml")
	viperCfg.AddConfigPath("/usr/local/etc/")
	// TODO: xdg_config || .config
	if err := viperCfg.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// ignore error
		} else {
			panic(fmt.Errorf("fatal error config file: %w", err))
		}
	}

	// Config file found and successfully parsed
	if iface, err := getDefaultInterface(); err != nil {
		viperCfg.SetDefault(CFG_INTERFACE, "eth0")
	} else {
		viperCfg.SetDefault(CFG_INTERFACE, iface)
	}
	// TODO: Verificar se interface existe
	cfgInterface := viperCfg.GetString(CFG_INTERFACE)
	if err := checkIfaceExists(cfgInterface); err != nil {
		panic(err)
	}

	viperCfg.SetDefault(CFG_DEST_DOMAIN_NAME, []string{"google.com"})
	cfgDestinationDomainNames := viperCfg.GetStringSlice(CFG_DEST_DOMAIN_NAME)

	cfgDnsList := viperCfg.GetStringSlice(CFG_DNS_LIST)

	messageQueue := MessageQueue{}
	messageQueue.Notify("Using interface: " + cfgInterface)
	newIps := checkNewIpAddresses(&messageQueue, cfgInterface)
	oldIps := checkOldIpAddresses(&messageQueue)
	if verificarDiferença(newIps, oldIps, &messageQueue) {
		if err := salvarIps(newIps); err != nil {
			panic(err)
		}
	}
	checkIpConnection(newIps, cfgDestinationDomainNames, &messageQueue)
	verificarDns(cfgDnsList, newIps, &messageQueue)
}
