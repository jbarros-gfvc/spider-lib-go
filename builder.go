package spider

// MessageBuilder oferece uma interface fluente para compor blocos de caracteres
// formatados (cores, fontes, cursor, velocidade, efeitos, gráficos e texto
// acentuado) para envio ao painel Spider.
//
// MessageBuilder não é seguro para uso concorrente pela mesma instância sem
// sincronização externa.
type MessageBuilder struct {
	buf []byte
}

// NewMessageBuilder cria uma nova instância vazia de MessageBuilder.
func NewMessageBuilder() *MessageBuilder {
	return &MessageBuilder{}
}

// Text adiciona texto convertendo automaticamente caracteres acentuados para a
// tabela nativa do painel Spider.
func (b *MessageBuilder) Text(s string) *MessageBuilder {
	b.buf = append(b.buf, EncodeText(s)...)
	return b
}

// Color define a cor ou padrão cromático para os caracteres subsequentes.
func (b *MessageBuilder) Color(c Color) *MessageBuilder {
	b.buf = append(b.buf, byte(c))
	return b
}

// Speed define a velocidade de rolagem do texto.
func (b *MessageBuilder) Speed(s Speed) *MessageBuilder {
	b.buf = append(b.buf, byte(s))
	return b
}

// Cursor define a posição do cursor e o modo de edição de linhas.
func (b *MessageBuilder) Cursor(c Cursor) *MessageBuilder {
	b.buf = append(b.buf, byte(c))
	return b
}

// Font define o tipo e o estilo dos caracteres subsequentes.
func (b *MessageBuilder) Font(f Font) *MessageBuilder {
	b.buf = append(b.buf, byte(f))
	return b
}

// Effect insere um comando de efeito especial ou função de tela.
func (b *MessageBuilder) Effect(e Effect) *MessageBuilder {
	b.buf = append(b.buf, byte(e))
	return b
}

// Graphic insere um gráfico pré-gravado de fábrica.
func (b *MessageBuilder) Graphic(g PreRecordedGraphic) *MessageBuilder {
	b.buf = append(b.buf, byte(g))
	return b
}

// GraphicRaw insere um código de gráfico customizado bruto.
func (b *MessageBuilder) GraphicRaw(code byte) *MessageBuilder {
	b.buf = append(b.buf, code)
	return b
}

// Pause insere uma ou mais pausas estáticas (~2s por repetição).
// Se times não for informado, insere 1 pausa.
func (b *MessageBuilder) Pause(times ...int) *MessageBuilder {
	n := repeatCount(times)
	for i := 0; i < n; i++ {
		b.buf = append(b.buf, byte(EffectPause))
	}
	return b
}

// Blink insere o efeito pisca (3 repetições).
func (b *MessageBuilder) Blink() *MessageBuilder {
	b.buf = append(b.buf, byte(EffectBlink))
	return b
}

// Clock insere exibição de relógio (~3s por comando).
// Se times não for informado, insere 1 comando.
func (b *MessageBuilder) Clock(times ...int) *MessageBuilder {
	n := repeatCount(times)
	for i := 0; i < n; i++ {
		b.buf = append(b.buf, byte(EffectClock))
	}
	return b
}

// Calendar insere exibição de calendário (~3s por comando).
// Se times não for informado, insere 1 comando.
func (b *MessageBuilder) Calendar(times ...int) *MessageBuilder {
	n := repeatCount(times)
	for i := 0; i < n; i++ {
		b.buf = append(b.buf, byte(EffectCalendar))
	}
	return b
}

// Raw insere bytes brutos diretamente no buffer da mensagem.
func (b *MessageBuilder) Raw(data ...byte) *MessageBuilder {
	b.buf = append(b.buf, data...)
	return b
}

// Clear limpa o buffer interno do builder, permitindo reutilização.
func (b *MessageBuilder) Clear() *MessageBuilder {
	b.buf = b.buf[:0]
	return b
}

// Build retorna uma cópia dos bytes compilados da mensagem.
func (b *MessageBuilder) Build() []byte {
	out := make([]byte, len(b.buf))
	copy(out, b.buf)
	return out
}

// Len retorna o tamanho atual do buffer interno em bytes.
func (b *MessageBuilder) Len() int {
	return len(b.buf)
}

func repeatCount(times []int) int {
	if len(times) == 0 {
		return 1
	}
	if times[0] <= 0 {
		return 0
	}
	return times[0]
}
