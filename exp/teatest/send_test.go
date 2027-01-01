package teatest_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
)

func TestAppSendToOtherProgram(t *testing.T) {
	m1 := &connectedModel{
		name: "m1",
		rcvd: make(chan ping, 10),
	}
	m2 := &connectedModel{
		name: "m2",
		rcvd: make(chan ping, 10),
	}

	tm1 := teatest.NewTestModel(t, m1, teatest.WithInitialTermSize(70, 30))
	t.Cleanup(func() {
		if err := tm1.Quit(); err != nil {
			t.Fatal(err)
		}
	})
	tm2 := teatest.NewTestModel(t, m2, teatest.WithInitialTermSize(70, 30))
	t.Cleanup(func() {
		if err := tm2.Quit(); err != nil {
			t.Fatal(err)
		}
	})
	m1.programs = append(m1.programs, tm2)
	m2.programs = append(m2.programs, tm1)

	// Update blocks until the other program takes the ping, so only one of them
	// may send at a time.
	tm1.Type("pp")
	m2.waitForPings(t, 2)
	tm2.Type("pppp")
	m1.waitForPings(t, 4)

	tm1.Type("q")
	tm2.Type("q")

	for _, tm := range []*teatest.TestModel{tm1, tm2} {
		out := readBts(t, tm.FinalOutput(t, teatest.WithFinalTimeout(time.Second)))
		for _, want := range []string{"from m1", "from m2"} {
			if !bytes.Contains(out, []byte(want)) {
				t.Errorf("output does not contain %q: %q", want, out)
			}
		}
	}

	// The raw output depends on how many frames were rendered, so compare the
	// final views.
	view1 := tm1.FinalModel(t).View()
	view2 := tm2.FinalModel(t).View()
	if view1 != view2 {
		t.Errorf("view of both models should be the same, got:\n%v\nand:\n%v\n", view1, view2)
	}

	teatest.RequireEqualOutput(t, []byte(view1))
}

type connectedModel struct {
	name     string
	programs []interface{ Send(tea.Msg) }
	msgs     []string
	rcvd     chan ping
}

func (m *connectedModel) waitForPings(tb testing.TB, n int) {
	tb.Helper()
	timeout := time.After(5 * time.Second)
	for i := range n {
		select {
		case <-m.rcvd:
		case <-timeout:
			tb.Fatalf("%s received %d pings, expected %d", m.name, i, n)
		}
	}
}

type ping string

func (m *connectedModel) Init() tea.Cmd {
	return nil
}

func (m *connectedModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "p":
			send := ping("from " + m.name)
			m.msgs = append(m.msgs, string(send))
			for _, p := range m.programs {
				p.Send(send)
			}
			fmt.Printf("sent ping %q to others\n", send)
		case "q":
			return m, tea.Quit
		}
	case ping:
		fmt.Printf("rcvd ping %q on %s\n", msg, m.name)
		m.msgs = append(m.msgs, string(msg))
		m.rcvd <- msg
	}
	return m, nil
}

func (m *connectedModel) View() string {
	return "All pings:\n" + strings.Join(m.msgs, "\n")
}
