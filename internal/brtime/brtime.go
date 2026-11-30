// Package brtime representa o horário do ERP no fuso de São Paulo.
package brtime

import (
	"time"
	_ "time/tzdata"
)

// SaoPaulo é America/Sao_Paulo. O Brasil não usa horário de verão desde 2019.
var SaoPaulo = mustSaoPaulo()

func mustSaoPaulo() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return loc
}

// FormatHHMMSS grava o relógio de São Paulo no inteiro HHMMSS.
func FormatHHMMSS(t time.Time) int {
	local := t.In(SaoPaulo)
	return local.Hour()*10000 + local.Minute()*100 + local.Second()
}
