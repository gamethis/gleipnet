package iosxr

import (
	"testing"

	"github.com/gamethis/gleipnet/platform/platformtest"
)

func TestConformance(t *testing.T) { platformtest.Run(t, Descriptor()) }
