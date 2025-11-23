package main

import (
	"mateusjdev/network-check/internal"
)

func main() {
	config := internal.InicializarConfiguracao()
	internal.AddMessageListener(
		internal.NewConsoleListener(internal.InformationalLevel),
	)

	if config.TelegramBotToken != "" && config.TelegramChatID != 0 {
		internal.AddMessageListener(
			internal.NewTelegramListener(
				internal.WarningLevel,
				config.TelegramBotToken,
				config.TelegramChatID,
			),
		)
	}
	internal.Info("Utilizando interface: " + config.Interface)
	novosIps := internal.VerificarEnderecosIface(config.Interface)
	antigosIps := internal.LerIps()
	if internal.VerificarDiferencaIps(novosIps, antigosIps) {
		if err := internal.SalvarIps(novosIps); err != nil {
			panic(err)
		}
	}

	internal.VerificarConexaoIps(novosIps, config.DestinationDomainNames)
	internal.ConferirDns(config.DnsList, novosIps)
}
