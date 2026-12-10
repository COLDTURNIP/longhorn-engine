package cmd

import (
	"context"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/urfave/cli/v3"

	lhnet "github.com/longhorn/go-common-libs/net"

	"github.com/longhorn/longhorn-engine/pkg/controller"
	"github.com/longhorn/longhorn-engine/pkg/frontend/tgt"
	"github.com/longhorn/longhorn-engine/pkg/types"
)

// TestControllerCmd checks the --ip-family flag of the controller command, on
// startup and on live upgrade.
func TestControllerCmd(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want lhnet.IPFamily
		bad  bool
	}{
		{name: "omitted"},
		{name: "empty", args: []string{"--ip-family="}},
		{name: "ipv4", args: []string{"--ip-family", "ipv4"}, want: lhnet.IPFamilyIPv4},
		{name: "ipv6", args: []string{"--ip-family", "ipv6"}, want: lhnet.IPFamilyIPv6},
		{name: "shared parser case folding", args: []string{"--ip-family", "IPv6"}, want: lhnet.IPFamilyIPv6},
		{name: "invalid", args: []string{"--ip-family", "ip4"}, bad: true},
		{name: "default is not a family", args: []string{"--ip-family", "default"}, bad: true},
		{name: "whitespace is invalid", args: []string{"--ip-family", " ipv6"}, bad: true},
	}
	for _, upgrade := range []bool{false, true} {
		for _, tt := range tests {
			t.Run(tt.name+map[bool]string{false: "/startup", true: "/upgrade"}[upgrade], func(t *testing.T) {
				command := ControllerCmd()
				called := false
				// Exercise the real command/flag parser and validator without
				// starting a controller server or touching any iSCSI devices.
				command.Action = func(_ context.Context, c *cli.Command) error {
					called = true
					family, err := lhnet.ParseIPFamily(c.String("ip-family"))
					if err != nil {
						return err
					}
					if family != tt.want || c.Bool("upgrade") != upgrade {
						t.Fatalf("family/upgrade = %q/%v, want %q/%v", family, c.Bool("upgrade"), tt.want, upgrade)
					}
					timeout := 542 * time.Second
					frontend, err := controller.NewFrontend(types.EngineFrontendBlockDev, timeout, family)
					want := tgt.New(types.EngineFrontendBlockDev, 60*time.Second, 15*time.Second, timeout, tt.want)
					if err != nil || !reflect.DeepEqual(frontend, want) {
						t.Fatalf("parsed family not propagated to frontend: %v", err)
					}
					return nil
				}
				app := &cli.Command{Name: "engine", Commands: []*cli.Command{command}, Writer: io.Discard, ErrWriter: io.Discard}
				args := append([]string{"engine", "controller", "volume"}, tt.args...)
				if upgrade {
					args = append(args, "--upgrade")
				}
				err := app.Run(t.Context(), args)
				if tt.bad {
					if err == nil || !strings.Contains(err.Error(), "invalid IP family") || called {
						t.Fatalf("invalid family: error/action = %v/%v", err, called)
					}
				} else if err != nil || !called {
					t.Fatalf("valid family: error/action = %v/%v", err, called)
				}
			})
		}
	}
}
