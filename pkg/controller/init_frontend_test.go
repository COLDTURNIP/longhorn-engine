package controller

import (
	"reflect"
	"testing"
	"time"

	lhnet "github.com/longhorn/go-common-libs/net"

	"github.com/longhorn/longhorn-engine/pkg/frontend/tgt"
	"github.com/longhorn/longhorn-engine/pkg/types"
)

func TestNewFrontend(t *testing.T) {
	families := []lhnet.IPFamily{lhnet.IPFamilyUnspecified, lhnet.IPFamilyIPv4, lhnet.IPFamilyIPv6}

	t.Run("tgt frontends keep the family", func(t *testing.T) {
		timeout := 542 * time.Second
		for _, family := range families {
			for _, name := range []string{types.EngineFrontendBlockDev, types.EngineFrontendISCSI} {
				got, err := NewFrontend(name, timeout, family)
				if err != nil {
					t.Fatal(err)
				}
				want := tgt.New(name, defaultScsiTimeout, defaultIscsiAbortTimeout, timeout, family)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s frontend lost family %q", name, family)
				}
			}
		}
	})

	t.Run("other frontends ignore the family", func(t *testing.T) {
		for _, name := range []string{"rest", "socket"} {
			want, err := NewFrontend(name, time.Second, lhnet.IPFamilyUnspecified)
			if err != nil {
				t.Fatal(err)
			}
			for _, family := range families[1:] {
				got, err := NewFrontend(name, time.Second, family)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s frontend changed for family %q: %v", name, family, err)
				}
			}
		}
	})

	t.Run("unsupported frontend", func(t *testing.T) {
		if _, err := NewFrontend("invalid", time.Second, lhnet.IPFamilyIPv6); err == nil {
			t.Fatal("unsupported frontend accepted")
		}
	})
}
