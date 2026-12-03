//go:build linux

package discovery

import "testing"

func TestParseQueueStates(t *testing.T) {
	input := `printer Epson_TM-T88IV_Raw is idle.
		enabled since Thu Dec  3 11:21:21 2026
printer POS-80 disabled since Fri Nov  6 11:54:47 2026 -
		Unplugged or turned off
`

	states, err := parseQueueStates(input)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	epson := states["Epson_TM-T88IV_Raw"]
	if epson.Status != "idle" || !epson.Enabled {
		t.Errorf("estado Epson inesperado: %+v", epson)
	}

	pos := states["POS-80"]
	if pos.Status != "disabled" || pos.Enabled {
		t.Errorf("estado POS-80 inesperado: %+v", pos)
	}

	if pos.StatusMessage != "Unplugged or turned off" {
		t.Errorf("mensagem inesperada: %q", pos.StatusMessage)
	}
}

func TestParseAccepting(t *testing.T) {
	states := map[string]queueState{}

	parseAccepting(
		"Epson_TM-T88IV_Raw accepting requests since Thu Dec 3\n"+
			"POS-80 not accepting requests since Fri Nov 6\n",
		states,
	)

	if !states["Epson_TM-T88IV_Raw"].Accepting {
		t.Error("Epson deveria aceitar trabalhos")
	}

	if states["POS-80"].Accepting {
		t.Error("POS-80 não deveria aceitar trabalhos")
	}
}
