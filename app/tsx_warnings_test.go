package main

// A raw text child in a non-Text node is not shown (nsgo-tsx dom.go insertBefore
// logs "text is shown only inside <Text>"). The gallery walk renders every
// screen; no screen may log an nsgo-tsx warning.

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func TestNoTSXWarnings(t *testing.T) {
	prev := log.Writer()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	uxWalkGallery(t)

	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if strings.Contains(line, "nsgo:") {
			t.Errorf("nsgo-tsx warning while rendering the gallery: %s", line)
		}
	}
}
