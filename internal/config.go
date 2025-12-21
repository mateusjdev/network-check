package internal

import (
	"fmt"

	"github.com/spf13/viper"
)

const (
	CFG_INTERFACE          = "interface"
	CFG_CONNECTION_DOMAINS = "connection.domains"
	CFG_DNS_DOMAINS        = "dns.domains"
	CFG_DNS_INTERVAL       = "dns.interval"
	CFG_TELEGRAM_TOKEN     = "log.telegram.token"
	CFG_TELEGRAM_CHAT_ID   = "log.telegram.chatId"
)

type Config struct {
	Interface         string
	ConnectionDomains []string
	DnsDomains        []string
	DnsInterval       int64
	TelegramBotToken  string
	TelegramChatID    int64
}

func InicializarConfiguracao() Config {
	// TODO: Consider windows
	viperCfg := viper.New()
	viperCfg.SetConfigName("network-check")
	viperCfg.SetConfigType("toml")
	viperCfg.AddConfigPath("/usr/local/etc/")

	viperCfg.SetDefault(CFG_DNS_INTERVAL, 3600)
	viperCfg.SetDefault(CFG_CONNECTION_DOMAINS, []string{"google.com"})

	// TODO: xdg_config || .config
	if err := viperCfg.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// ignore error
		} else {
			panic(fmt.Errorf("fatal error config file: %w", err))
		}
	}
	// Config file found and successfully parsed

	var cfgInterface string
	if viperCfg.IsSet(CFG_INTERFACE) {
		cfgInterface = viperCfg.GetString(CFG_INTERFACE)
		if err := VerificarInterfaceValida(cfgInterface); err != nil {
			Error(err.Error())
			panic(fmt.Errorf("não foi possível utilizar a interface %s", cfgInterface))
		}
	} else {
		iface, err := LerInterfacePadrao()
		if err != nil {
			Error(err.Error())
			panic(fmt.Errorf("não foi possível identificar a interface padrão"))
		}
		cfgInterface = iface
	}

	cfgDestinationDomainNames := viperCfg.GetStringSlice(CFG_CONNECTION_DOMAINS)
	cfgDnsList := viperCfg.GetStringSlice(CFG_DNS_DOMAINS)
	cfgDnsInterval := viperCfg.GetInt64(CFG_DNS_INTERVAL)

	cfgTelegramBotToken := viperCfg.GetString(CFG_TELEGRAM_TOKEN)
	cfgTelegramChatID := viperCfg.GetInt64(CFG_TELEGRAM_CHAT_ID)

	return Config{
		Interface:         cfgInterface,
		DnsDomains:        cfgDnsList,
		DnsInterval:       cfgDnsInterval,
		ConnectionDomains: cfgDestinationDomainNames,
		TelegramBotToken:  cfgTelegramBotToken,
		TelegramChatID:    cfgTelegramChatID,
	}
}
