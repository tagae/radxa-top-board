package main

import (
	"fmt"
	"os"
	"strconv"

	"radxa-penta-sata/api"
	"radxa-penta-sata/client"
	"radxa-penta-sata/sys"

	"github.com/spf13/cobra"
)

func main() {
	var configPath string
	var fontDir string
	var socketPath string

	root := &cobra.Command{
		Use:           "radxa-penta-sata",
		Short:         "Fan control and OLED display for the Radxa Penta SATA HAT",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().StringVarP(&configPath, "config", "c", "radxa-penta-sata.conf", "path to config file")
	root.PersistentFlags().StringVar(&fontDir, "fonts", "/usr/share/consolefonts", "directory containing PSF fonts")
	root.PersistentFlags().StringVar(&socketPath, "socket", "radxa-penta-sata.sock", "path to control socket")

	root.AddCommand(
		serveCmd(&configPath, &fontDir, &socketPath),
		statusCmd(&configPath, &socketPath),
		fanCmd(&socketPath),
		displayCmd(&socketPath),
	)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serveCmd(configPath, fontDir, socketPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the fan and display service",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := LoadConfig(*configPath)
			drives := &sys.Drives{}
			drives.Update()
			return serve(cfg, drives, *fontDir, *socketPath)
		},
	}
}

func displayCmd(socketPath *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "display",
		Short: "Control the display",
	}
	set := func(enabled bool) error { return client.New(*socketPath).SetDisplay(enabled) }
	cmd.AddCommand(
		&cobra.Command{
			Use:   "enable",
			Short: "Enable the display",
			RunE:  func(*cobra.Command, []string) error { return set(true) },
		},
		&cobra.Command{
			Use:   "disable",
			Short: "Disable the display",
			RunE:  func(*cobra.Command, []string) error { return set(false) },
		},
	)
	return cmd
}

func fanCmd(socketPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "fan <speed|auto>",
		Short: "Set fan speed (0–100), or return to automatic",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := fanRequest(args[0])
			if err != nil {
				return err
			}
			result, err := client.New(*socketPath).SetFan(req)
			if err != nil {
				return err
			}
			fmt.Println(fanLine(result))
			return nil
		},
	}
}

// fanRequest interprets the argument of the fan subcommand.
func fanRequest(arg string) (api.FanRequest, error) {
	if arg == api.FanAuto {
		return api.FanRequest{Mode: api.FanAuto}, nil
	}
	speed, err := strconv.Atoi(arg)
	if err != nil || speed < 0 || speed > 100 {
		return api.FanRequest{}, fmt.Errorf("speed must be %q or an integer between 0 and 100", api.FanAuto)
	}
	return api.FanRequest{Mode: api.FanManual, Speed: &speed}, nil
}

func statusCmd(configPath, socketPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Print current board status",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Fan and drive temperatures come from the service. The rest
			// needs no privileges and is read here.
			status, err := client.New(*socketPath).Status()
			if err != nil {
				return err
			}
			cfg := LoadConfig(*configPath)

			fmt.Println(sys.GetUptime())
			fmt.Println(sys.GetIP())
			fmt.Println(sys.GetMemory())
			fmt.Println(sys.GetCPUTemp(cfg.Display.FTemp))

			for _, drive := range status.Drives {
				temp := "N/A"
				if drive.Temperature != nil {
					temp = fmt.Sprintf("%.0f°C", *drive.Temperature)
				}
				usage := sys.DiskUsagePct(sys.MountpointOf("/dev/" + drive.Name))
				fmt.Printf("Drive %s: %s  Disk: %s\n", drive.Name, temp, usage)
			}

			fmt.Println(fanLine(status.Fan))
			return nil
		},
	}
}

// fanLine describes the fan for people.
func fanLine(f api.Fan) string {
	line := "Fan: N/A"
	if f.Speed != nil {
		line = fmt.Sprintf("Fan: %d%%", *f.Speed)
	}
	switch {
	case f.Mode != api.FanManual || f.Setting == nil:
		return line
	case f.Speed != nil && *f.Speed != *f.Setting:
		return fmt.Sprintf("%s (set to %d%%, overridden to protect the drives)", line, *f.Setting)
	default:
		return line + " (manual)"
	}
}
