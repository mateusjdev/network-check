package internal

import (
	"fmt"

	"github.com/spf13/viper"
)

type IpAddressList []string

// TODO: Substituir viper por outra biblioteca para salvar dados do runtime

func CriarConfig() *viper.Viper {
	viperTmp := viper.New()
	viperTmp.AddConfigPath("/var/tmp/")
	viperTmp.SetConfigType("json")
	viperTmp.SetConfigName("network-check.tmp")
	return viperTmp
}

func LerIps() IpAddressList {
	viperTmp := CriarConfig()
	if err := viperTmp.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			Info("O arquivo temporário não existe!")
		} else {
			panic(fmt.Errorf("fatal error config file: %w", err))
		}
	}

	ips := viperTmp.GetStringSlice("ips")

	if len(ips) == 0 {
		Info("Não há IPs antigos no arquivo.")
	}

	return ips
}

func SalvarIps(ips IpAddressList) error {
	viperTmp := CriarConfig()
	viperTmp.Set("ips", ips)
	if err := viperTmp.SafeWriteConfig(); err != nil {
		return err
	}
	// fmt.printf("Arquivo atualizado")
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
