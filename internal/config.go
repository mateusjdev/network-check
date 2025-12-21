package internal

import (
	"fmt"

	"github.com/spf13/viper"
)

const (
	CFG_INTERFACE          = "interface"
	CFG_DEST_DOMAIN_NAME   = "destinationDomainNames"
	CFG_DNS_LIST           = "dnsList"
	CFG_TELEGRAM_BOT_TOKEN = "telegramBotToken"
	CFG_TELEGRAM_CHAT_ID   = "telegramChatID"
)

type Config struct {
	Interface              string
	DestinationDomainNames []string
	DnsList                []string
	TelegramBotToken       string
	TelegramChatID         int64
}

func InicializarConfiguracao() Config {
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
	if iface, err := LerInterfacePadrao(); err != nil {
		viperCfg.SetDefault(CFG_INTERFACE, "eth0")
	} else {
		viperCfg.SetDefault(CFG_INTERFACE, iface)
	}
	// TODO: Verificar se interface existe
	cfgInterface := viperCfg.GetString(CFG_INTERFACE)
	if err := VerificarInterfaceValida(cfgInterface); err != nil {
		Error("Não foi possível identificar a interface.")
		panic(err)
	}
	viperCfg.SetDefault(CFG_DEST_DOMAIN_NAME, []string{"google.com"})
	cfgDestinationDomainNames := viperCfg.GetStringSlice(CFG_DEST_DOMAIN_NAME)
	cfgDnsList := viperCfg.GetStringSlice(CFG_DNS_LIST)

	cfgTelegramBotToken := viperCfg.GetString(CFG_TELEGRAM_BOT_TOKEN)
	cfgTelegramChatID := viperCfg.GetInt64(CFG_TELEGRAM_CHAT_ID)

	return Config{
		Interface:              cfgInterface,
		DnsList:                cfgDnsList,
		DestinationDomainNames: cfgDestinationDomainNames,
		TelegramBotToken:       cfgTelegramBotToken,
		TelegramChatID:         cfgTelegramChatID,
	}
}
