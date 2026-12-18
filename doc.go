// Package spider implementa comunicação e controle de painéis eletrônicos de
// LED Spider via RS-232, RS-485 e TCP/IP utilizando exclusivamente a biblioteca
// padrão do Go (zero dependências externas).
//
// O pacote implementa o protocolo oficial Spider:
//   - Enquadramento de frames (SOH, STX, DEST, CMD, NCHAR, Payload, ETX, BCC)
//   - Cálculo e validação de redundância (BCC de STX até ETX inclusive)
//   - Codificação de acentuação nativa do painel
//   - Construtor fluente de mensagens formatadas (MessageBuilder)
//   - Comandos de alto nível (QuickMessage, CancelQuickMessage, SetRelay)
//   - Transportes nativos: Serial (Windows kernel32 e Linux termios), TCP/IP,
//     Stream (io.ReadWriter) e Mock para testes unitários
//
// Exemplo básico via TCP/IP:
//
//	client := spider.NewTCPClient("192.168.1.100", 4001)
//	defer client.Close()
//
//	if err := client.SendQuickMessage("PRODUÇÃO INICIADA", 0); err != nil {
//	    log.Fatal(err)
//	}
package spider
