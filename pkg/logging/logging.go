package logging

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pterm/pterm"
)

var (
	OutputWriter io.Writer      = os.Stdout
	ErrorWriter  io.Writer      = os.Stderr
	Level        pterm.LogLevel = pterm.LogLevelInfo
	CustomLogger                = &pterm.Logger{
		Level:    Level,
		Writer:   OutputWriter,
		MaxWidth: 1000,
	}
	Info = pterm.PrefixPrinter{
		MessageStyle: &pterm.ThemeDefault.DescriptionMessageStyle,
		Prefix: pterm.Prefix{
			Style: &pterm.ThemeDefault.InfoPrefixStyle,
			Text:  " INFO  ",
		},
		Writer: OutputWriter,
	}
	Success = pterm.PrefixPrinter{
		MessageStyle: &pterm.ThemeDefault.DescriptionMessageStyle,
		Prefix: pterm.Prefix{
			Style: &pterm.ThemeDefault.SuccessPrefixStyle,
			Text:  "SUCCESS",
		},
		Writer: OutputWriter,
	}
	Error = pterm.PrefixPrinter{
		MessageStyle: &pterm.ThemeDefault.ErrorMessageStyle,
		Prefix: pterm.Prefix{
			Style: &pterm.ThemeDefault.ErrorPrefixStyle,
			Text:  " ERROR ",
		},
		Writer: ErrorWriter,
	}
	Fatal = pterm.PrefixPrinter{
		MessageStyle: &pterm.ThemeDefault.FatalMessageStyle,
		Prefix: pterm.Prefix{
			Style: &pterm.ThemeDefault.FatalPrefixStyle,
			Text:  " FATAL ",
		},
		Writer: ErrorWriter,
		Fatal:  true,
	}
	Warning = pterm.PrefixPrinter{
		MessageStyle: &pterm.ThemeDefault.WarningMessageStyle,
		Prefix: pterm.Prefix{
			Style: &pterm.ThemeDefault.WarningPrefixStyle,
			Text:  "WARNING",
		},
		Writer: ErrorWriter,
	}
	Skip = pterm.PrefixPrinter{
		MessageStyle: pterm.NewStyle(pterm.FgDarkGray),
		Prefix: pterm.Prefix{
			Style: pterm.NewStyle(pterm.FgBlack, pterm.BgGray),
			Text:  " SKIP  ",
		},
		Writer: OutputWriter,
	}
)

func Init() {
	CustomLogger.Level = Level

	CustomLogger.Writer = OutputWriter
	Info.Writer = OutputWriter
	Success.Writer = OutputWriter
	Error.Writer = ErrorWriter
	Fatal.Writer = ErrorWriter
	Warning.Writer = OutputWriter
	Skip.Writer = OutputWriter
}

func Debug(message string) {
	CustomLogger.
		WithTime(false).
		Debug(message)
}

func Debugf(message string, args ...any) {
	Debug(
		fmt.Sprintf(message, args...),
	)
}

func Trace(message string) {
	CustomLogger.
		WithTime(false).
		Trace(message)
}

func Tracef(message string, args ...any) {
	Trace(
		fmt.Sprintf(message, args...),
	)
}

func Customf(prefixFgColor pterm.Color, prefixBgColor pterm.Color, messageFgColor pterm.Color, messageBgColor pterm.Color, prefix string, message string, args ...any) {
	prefixWidth := 9
	prefixPaddingLeft := (prefixWidth - len(prefix)) / 2
	prefixPaddingRight := prefixWidth - len(prefix) - prefixPaddingLeft

	prefixStyle := pterm.NewStyle(prefixFgColor, prefixBgColor)
	suffixStyle := pterm.NewStyle(messageFgColor, messageBgColor)
	prefixStyle.Print(strings.Repeat(" ", prefixPaddingLeft) + prefix + strings.Repeat(" ", prefixPaddingRight))
	suffixStyle.Printfln(" "+message, args...)
}

func HandleError(err error, message string, a ...any) error {
	fullMessage := fmt.Sprintf(message, a...)
	Error.Println(fullMessage)
	if Level == pterm.LogLevelDebug {
		Debugf("Error details: %v", err)
	}
	return fmt.Errorf("(Increase verbosity for more details, e.g. --debug)")
}
