package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
	"strings"
)

type DebugLevel uint32

const (
	DebugNone DebugLevel = iota
	DebugFatal
	DebugError
	DebugWarning
	DebugNotice
	DebugInfo
	DebugDebug
	DebugPedantic
)

var debugLevelNames = []string{
	"NONE",
	"FATAL",
	"ERROR",
	"WARNING",
	"NOTICE",
	"INFO",
	"DEBUG",
	"PEDANTIC",
}

func (l DebugLevel) String() string {
	if int(l) >= 0 && int(l) < len(debugLevelNames) {
		return debugLevelNames[l]
	}
	return fmt.Sprintf("LEVEL_%d", l)
}

type DebugData struct {
	CurrentLevel DebugLevel
	FunctionName bool
	Colors       bool
	Items        map[string]bool
	Output       *os.File
}

func DebugLevelFromString(s string) (DebugLevel, error) {
	upperS := strings.ToUpper(s)

	for i, name := range debugLevelNames {
		if name == upperS {
			return DebugLevel(i), nil
		}
	}

	return DebugNone, fmt.Errorf("invalid debug level name: %s", s)
}

func (d *DebugData) DebugPrintf(level DebugLevel, format string, a ...interface{}) (int, error) {
	if level > d.CurrentLevel {
		return 0, nil
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	severity := level.String()

	if !d.FunctionName {
		newFormat := fmt.Sprintf("[%s] [%s] %s", timestamp, severity, format)
		fmt.Printf(ColorLevels[uint32(level)])
		tmp, terr := fmt.Fprintf(d.Output, newFormat, a...)
		fmt.Printf(colorReset)
		return tmp, terr
	}

	pc, _, _, ok := runtime.Caller(1)
	funcName := "Unknown"
	if ok {
		if fn := runtime.FuncForPC(pc); fn != nil {
			funcName = fn.Name()
		}
	}

	if len(d.Items) == 0 || d.Items[funcName] {
		newFormat := fmt.Sprintf("[%s] [%s] [%s] %s", timestamp, severity, funcName, format)
		fmt.Printf(ColorLevels[uint32(level)])
		tmp, terr := fmt.Fprintf(d.Output, newFormat, a...)
		fmt.Printf(colorReset)
		return tmp, terr
	}

	return 0, nil
}

func NewDebug(level uint32) DebugLevel {
	if level > uint32(DebugPedantic) {
		return DebugNone
	}
	return DebugLevel(level)
}
func (d *DebugData) AddFunction(name string) {
	if d.Items == nil {
		d.Items = make(map[string]bool)
	}
	d.Items[name] = true
}
func (d *DebugData) RemoveFunction(name string) {
	if d.Items == nil {
		return
	}
	delete(d.Items, name)
}

func ParseDebugLevel(s string) (DebugLevel, error) {
	s = strings.ToUpper(s)
	for i, name := range debugLevelNames {
		if s == name {
			return DebugLevel(i), nil
		}
	}
	return DebugNone, fmt.Errorf("invalid debug level: %q", s)
}
