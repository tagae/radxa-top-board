package main

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"radxa-penta-sata/api"
	"radxa-penta-sata/client"
	"radxa-penta-sata/fan"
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
		statusCmd(&configPath),
		fanCmd(),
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
	send := func(name string) error { return client.Send(*socketPath, name) }
	cmd.AddCommand(
		&cobra.Command{
			Use:   "enable",
			Short: "Enable the display",
			RunE:  func(*cobra.Command, []string) error { return send(api.EnableDisplay) },
		},
		&cobra.Command{
			Use:   "disable",
			Short: "Disable the display",
			RunE:  func(*cobra.Command, []string) error { return send(api.DisableDisplay) },
		},
	)
	return cmd
}

func fanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "fan <speed>",
		Short: "Set fan speed (0–100)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			speed, err := strconv.Atoi(args[0])
			if err != nil || speed < 0 || speed > 100 {
				return fmt.Errorf("speed must be an integer between 0 and 100")
			}
			pwm, err := fan.OpenPWM()
			if err != nil {
				return err
			}
			pwm.Write(1.0 - float64(speed)/100.0)
			fmt.Printf("Fan speed set to %d%%\n", speed)
			// Software PWM requires the process to stay alive to keep
			// generating pulses; block until the user interrupts.
			sig := make(chan os.Signal, 1)
			signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
			<-sig
			return nil
		},
	}
}

func statusCmd(configPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Print current board status",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := LoadConfig(*configPath)
			drives := &sys.Drives{}
			drives.Update()

			fmt.Println(sys.GetUptime())
			fmt.Println(sys.GetIP())
			fmt.Println(sys.GetMemory())
			fmt.Println(sys.GetCPUTemp(cfg.Display.FTemp))

			disks := drives.List()
			temps := sys.DriveTemps(disks)
			for _, disk := range disks {
				mp := sys.MountpointOf("/dev/" + disk)
				usage := sys.DiskUsagePct(mp)
				if t, ok := temps[disk]; ok {
					fmt.Printf("Drive %s: %.0f°C  Disk: %s\n", disk, t, usage)
				} else {
					fmt.Printf("Drive %s: N/A  Disk: %s\n", disk, usage)
				}
			}

			dc := cfg.Fan.DrivesDC(disks, temps)
			fmt.Printf("Fan: %d%%\n", int((1-dc)*100))
			return nil
		},
	}
}
