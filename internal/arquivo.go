package internal

import (
	"encoding/json"
	"fmt"
	"os"
)

type IpAddressList []string

// TODO: Substituir viper por outra biblioteca para salvar dados do runtime

const path = "/var/tmp/network-check.tmp.json"

func LerIps() IpAddressList {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			Info("O arquivo temporário não existe!")
			return IpAddressList{}
		}
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	var payload struct {
		Ips []string `json:"ips"`
	}

	if err := json.Unmarshal(data, &payload); err != nil {
		panic(fmt.Errorf("fatal error parsing config file: %w", err))
	}

	ips := payload.Ips

	if len(ips) == 0 {
		Info("Não há IPs antigos no arquivo.")
	}

	return ips
}

func SalvarIps(ips IpAddressList) error {
	payload := struct {
		Ips IpAddressList `json:"ips"`
	}{
		Ips: ips,
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	// os.WriteFile will create or override the file as needed
	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}

	return nil
}

func VerificarDiferencaIps(newIps, oldIps []string) bool {
	newSet := make(map[string]bool)
	oldSet := make(map[string]bool)

	for _, ip := range newIps {
		newSet[ip] = true
	}
	for _, ip := range oldIps {
		oldSet[ip] = true
	}

	if len(oldIps) == 0 && len(newIps) > 0 {
		Info("Antes não havia IPs, agora há.")
		return true
	} else if len(oldIps) > 0 && len(newIps) == 0 {
		Info("Antes havia IPs, agora não há.")
		return true
	} else {
		var alteracoes = false
		for ip := range newSet {
			if !oldSet[ip] {
				Info("Novo IP detectado: " + ip)
				alteracoes = true
			}
		}
		for ip := range oldSet {
			if !newSet[ip] {
				Info("IP removido: " + ip)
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
