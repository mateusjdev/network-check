package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

type IpAddressList []string

// TODO: Substituir viper por outra biblioteca para salvar dados do runtime

type Runtime struct {
	Ips          *IpAddressList `json:"ips,omitempty"`
	LastDnsCheck *int64         `json:"last_dns_check,omitempty"`
}

const path = "/var/tmp/network-check.tmp.json"

func lerRuntime() (*Runtime, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.New("file not exists")
		}
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	runtime := Runtime{}
	if err := json.Unmarshal(data, &runtime); err != nil {
		panic(fmt.Errorf("fatal error parsing config file: %w", err))
	}

	return &runtime, nil
}

func escreverRuntime(runtime *Runtime) error {
	data, err := json.MarshalIndent(runtime, "", "  ")
	if err != nil {
		return err
	}

	// os.WriteFile will create or override the file as needed
	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}

	return nil
}

func LerTimestampConferirDns() time.Time {
	runtime, err := lerRuntime()
	if err != nil || runtime.LastDnsCheck == nil {
		return time.Unix(0, 0)
	}

	timestamp := runtime.LastDnsCheck
	return time.Unix(*timestamp, 0)
}

func SalvarTimestampConferirDns(timestamp time.Time) error {
	var runtime *Runtime
	runtime, _ = lerRuntime()
	lastDnsCheck := timestamp.Unix()
	if runtime == nil {
		runtime = &Runtime{
			LastDnsCheck: &lastDnsCheck,
		}
	} else {
		runtime.LastDnsCheck = &lastDnsCheck
	}
	return escreverRuntime(runtime)
}

func LerIps() IpAddressList {
	runtime, err := lerRuntime()
	if err != nil || runtime.Ips == nil || len(*runtime.Ips) == 0 {
		return IpAddressList{}
	}
	return *runtime.Ips
}

func SalvarIps(ips IpAddressList) error {
	var runtime *Runtime
	runtime, _ = lerRuntime()
	if runtime == nil {
		runtime = &Runtime{
			Ips: &ips,
		}
	} else {
		runtime.Ips = &ips
	}
	return escreverRuntime(runtime)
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
