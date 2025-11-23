package main

import "mateusjdev/network-check/internal"

func main() {
	config := internal.InicializarConfiguracao()

	messageQueue := internal.MessageQueue{}
	messageQueue.Notify("Using interface: " + config.Interface)
	novosIps := internal.VerificarEnderecosIface(&messageQueue, config.Interface)
	antigosIps := internal.LerIps(&messageQueue)
	if internal.VerificarDiferencaIps(novosIps, antigosIps, &messageQueue) {
		if err := internal.SalvarIps(novosIps); err != nil {
			panic(err)
		}
	}

	internal.VerificarConexaoIps(novosIps, config.DestinationDomainNames, &messageQueue)
	internal.ConferirDns(config.DnsList, novosIps, &messageQueue)
}
