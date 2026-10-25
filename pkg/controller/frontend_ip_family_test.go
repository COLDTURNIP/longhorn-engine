package controller

import (
	"reflect"
	"testing"
	"time"

	lhnet "github.com/longhorn/go-common-libs/net"

	"github.com/longhorn/longhorn-engine/pkg/frontend/tgt"
	"github.com/longhorn/longhorn-engine/pkg/types"
)

func TestFrontendIPFamilyPropagation(t *testing.T) {
	timeout := 542 * time.Second
	for _, family := range []lhnet.IPFamily{lhnet.IPFamilyUnspecified, lhnet.IPFamilyIPv4, lhnet.IPFamilyIPv6} {
		for _, name := range []string{types.EngineFrontendBlockDev, types.EngineFrontendISCSI} {
			startup, err := NewFrontendWithIPFamily(name, timeout, family)
			if err != nil {
				t.Fatal(err)
			}
			want := tgt.NewWithIPFamily(name, defaultScsiTimeout, defaultIscsiAbortTimeout, timeout, family)
			if !reflect.DeepEqual(startup, want) {
				t.Fatalf("startup frontend lost family %q", family)
			}
			for _, upgrade := range []bool{false, true} {
				c := NewControllerWithIPFamily("volume", nil, startup, upgrade, false, false, false,
					timeout, 8*time.Second, 16*time.Second, types.DataServerProtocolTCP, 5, 250, 0, 5, family)
				if c.ipFamily != family || c.frontend != startup || c.isUpgrade != upgrade {
					t.Fatalf("controller lost startup options for family %q, upgrade %v", family, upgrade)
				}
				// Emulate a fully stopped frontend. With no replicas,
				// StartFrontend configures it without any host/iSCSI operations.
				c.frontend = nil
				if err := c.StartFrontend(name); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(c.frontend, want) {
					t.Fatalf("StartFrontend lost family %q (upgrade %v)", family, upgrade)
				}
			}
			if family == lhnet.IPFamilyUnspecified {
				legacy, err := NewFrontend(name, timeout)
				if err != nil || !reflect.DeepEqual(startup, legacy) {
					t.Fatalf("default frontend constructor changed: %v", err)
				}
			}
		}
	}
}

func TestNonTgtFrontendIgnoresIPFamily(t *testing.T) {
	for _, name := range []string{"rest", "socket"} {
		want, err := NewFrontend(name, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		for _, family := range []lhnet.IPFamily{lhnet.IPFamilyIPv4, lhnet.IPFamilyIPv6} {
			got, err := NewFrontendWithIPFamily(name, time.Second, family)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%s frontend changed for family %q: %v", name, family, err)
			}
		}
	}
	if _, err := NewFrontendWithIPFamily("invalid", time.Second, lhnet.IPFamilyIPv6); err == nil {
		t.Fatal("unsupported frontend accepted")
	}
}

func TestDefaultControllerIPFamily(t *testing.T) {
	c := NewController("volume", nil, nil, false, false, false, false,
		time.Second, 8*time.Second, 16*time.Second, types.DataServerProtocolTCP, 5, 250, 0, 5)
	if c.ipFamily != lhnet.IPFamilyUnspecified {
		t.Fatalf("legacy controller family = %q", c.ipFamily)
	}
}
