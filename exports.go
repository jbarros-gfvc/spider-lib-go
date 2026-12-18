package spider

import (
	"github.com/jbarros-gfvc/spider-lib-go/protocol"
	"github.com/jbarros-gfvc/spider-lib-go/transport"
)

// Re-exportação de constantes de controle, comandos e limites do pacote protocol.
const (
	SOH = protocol.SOH
	STX = protocol.STX
	ETX = protocol.ETX
	ACK = protocol.ACK
	NAK = protocol.NAK

	CmdStartSending    = protocol.CmdStartSending
	CmdStopSending     = protocol.CmdStopSending
	CmdSendChar        = protocol.CmdSendChar
	CmdQuickMessage    = protocol.CmdQuickMessage
	CmdOutQuickMessage = protocol.CmdOutQuickMessage

	MaxPayloadSize = protocol.MaxPayloadSize
	MaxDestination = protocol.MaxDestination

	DefaultTimeout  = transport.DefaultTimeout
	DefaultRetries  = transport.DefaultRetries
	DefaultBaudRate = transport.DefaultBaudRate
	DefaultDest     = byte(1)
)

// Re-exportação de tipos enumerados e structs dos pacotes protocol e transport.
type (
	Speed              = protocol.Speed
	Cursor             = protocol.Cursor
	Effect             = protocol.Effect
	Font               = protocol.Font
	Color              = protocol.Color
	PreRecordedGraphic = protocol.PreRecordedGraphic
	Frame              = protocol.Frame

	Transport       = transport.Transport
	TCPTransport    = transport.TCPTransport
	SerialTransport = transport.SerialTransport
	StreamTransport = transport.StreamTransport
	MockTransport   = transport.MockTransport
)

// Re-exportação de valores de Speed.
const (
	Speed1 = protocol.Speed1
	Speed2 = protocol.Speed2
	Speed3 = protocol.Speed3
	Speed4 = protocol.Speed4
)

// Re-exportação de valores de Cursor.
const (
	CursorTopLine          = protocol.CursorTopLine
	CursorBottomLine       = protocol.CursorBottomLine
	CursorCenter           = protocol.CursorCenter
	CursorFixBottomEditTop = protocol.CursorFixBottomEditTop
	CursorFixTopEditBottom = protocol.CursorFixTopEditBottom
)

// Re-exportação de valores de Effect.
const (
	EffectClock          = protocol.EffectClock
	EffectCalendar       = protocol.EffectCalendar
	EffectPause          = protocol.EffectPause
	EffectBlink          = protocol.EffectBlink
	EffectOverlay        = protocol.EffectOverlay
	EffectRollUp         = protocol.EffectRollUp
	EffectRollDown       = protocol.EffectRollDown
	EffectOpenRight      = protocol.EffectOpenRight
	EffectBeepRelayOn    = protocol.EffectBeepRelayOn
	EffectLines          = protocol.EffectLines
	EffectPoints         = protocol.EffectPoints
	EffectOpenWindow     = protocol.EffectOpenWindow
	EffectCloseWindow    = protocol.EffectCloseWindow
	EffectPacman         = protocol.EffectPacman
	EffectTurtle         = protocol.EffectTurtle
	EffectGuillotine     = protocol.EffectGuillotine
	EffectRotate         = protocol.EffectRotate
	EffectLetterByLetter = protocol.EffectLetterByLetter
	EffectZoom           = protocol.EffectZoom
	EffectTemperature    = protocol.EffectTemperature
	EffectCountdown      = protocol.EffectCountdown
	EffectRelayOff       = protocol.EffectRelayOff
)

// Re-exportação de valores de Font.
const (
	Font1               = protocol.Font1
	Font1DoubleWidth    = protocol.Font1DoubleWidth
	Font1Expanded       = protocol.Font1Expanded
	Font1ExpandedDouble = protocol.Font1ExpandedDouble
	Font2               = protocol.Font2
	Font2DoubleWidth    = protocol.Font2DoubleWidth
	Font2Expanded       = protocol.Font2Expanded
	Font2ExpandedDouble = protocol.Font2ExpandedDouble
	Font3               = protocol.Font3
	Font3DoubleWidth    = protocol.Font3DoubleWidth
	Font3Expanded       = protocol.Font3Expanded
	Font3ExpandedDouble = protocol.Font3ExpandedDouble
)

// Re-exportação de valores de Color.
const (
	ColorGreenDim              = protocol.ColorGreenDim
	ColorGreenBright           = protocol.ColorGreenBright
	ColorGreenLime             = protocol.ColorGreenLime
	ColorYellow                = protocol.ColorYellow
	ColorAmber                 = protocol.ColorAmber
	ColorOrange                = protocol.ColorOrange
	ColorRedDim                = protocol.ColorRedDim
	ColorRedBright             = protocol.ColorRedBright
	ColorGradient              = protocol.ColorGradient
	ColorRedOnYellow           = protocol.ColorRedOnYellow
	ColorRedOnGreen            = protocol.ColorRedOnGreen
	ColorGreenOnRed            = protocol.ColorGreenOnRed
	ColorRedOnGreenShadowBlack = protocol.ColorRedOnGreenShadowBlack
	ColorGreenOnRedShadowBlack = protocol.ColorGreenOnRedShadowBlack
	ColorRedOnAmberShadowBlack = protocol.ColorRedOnAmberShadowBlack
	ColorRedShadowYellow       = protocol.ColorRedShadowYellow
	ColorGreenShadowOrange     = protocol.ColorGreenShadowOrange
	ColorYellowShadowGreen     = protocol.ColorYellowShadowGreen
)

// Re-exportação de valores de PreRecordedGraphic.
const (
	GraphicPhone      = protocol.GraphicPhone
	GraphicHearts     = protocol.GraphicHearts
	GraphicHelicopter = protocol.GraphicHelicopter
	GraphicAirplane   = protocol.GraphicAirplane
	GraphicScooter    = protocol.GraphicScooter
	GraphicBicycle    = protocol.GraphicBicycle
	GraphicCar        = protocol.GraphicCar
	GraphicGlasses    = protocol.GraphicGlasses
	GraphicHouse      = protocol.GraphicHouse
	GraphicKey        = protocol.GraphicKey
)

// Re-exportação de erros sentinela, mapa de acentos e funções dos subpacotes
// para ergonomia de importação única (equivalente ao __init__.py da versão Python).
var (
	AccentMap = protocol.AccentMap

	ErrInvalidDestination = protocol.ErrInvalidDestination
	ErrPayloadTooLarge    = protocol.ErrPayloadTooLarge
	ErrInvalidFrame       = protocol.ErrInvalidFrame
	ErrInvalidBCC         = protocol.ErrInvalidBCC
	ErrCommunication      = transport.ErrCommunication
	ErrTimeout            = transport.ErrTimeout
	ErrNAK                = transport.ErrNAK

	EncodeText                    = protocol.EncodeText
	CalculateBCC                  = protocol.CalculateBCC
	BuildFrame                    = protocol.BuildFrame
	ParseFrame                    = protocol.ParseFrame
	FormatQuickMessagePayload     = protocol.FormatQuickMessagePayload
	FormatQuickMessageTextPayload = protocol.FormatQuickMessageTextPayload
	BuildQuickMessageFrame        = protocol.BuildQuickMessageFrame
	BuildQuickMessageTextFrame    = protocol.BuildQuickMessageTextFrame
	BuildOutQuickMessageFrame     = protocol.BuildOutQuickMessageFrame

	SendFrame          = transport.SendFrame
	NewTCPTransport    = transport.NewTCPTransport
	NewSerialTransport = transport.NewSerialTransport
	NewStreamTransport = transport.NewStreamTransport
	NewMockTransport   = transport.NewMockTransport
)
