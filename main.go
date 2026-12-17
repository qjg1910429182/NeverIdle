package main

import (
	"flag"
	"fmt"
	"github.com/layou233/neveridle/controller"
	"github.com/layou233/neveridle/waste"
	"math"
	"os"
	"os/signal"
	"runtime"
	"syscall"
)

const Version = "0.2.4-hardened.1"

func validate(cp float64, memory int, periodic, network bool) error {
	if periodic || network {
		return fmt.Errorf("periodic CPU and network tests are disabled")
	}
	if math.IsNaN(cp) || math.IsInf(cp, 0) || cp < 0 || cp > 0.5 {
		return fmt.Errorf("cp must be between 0 and 0.5")
	}
	if memory < 0 || memory > 3 {
		return fmt.Errorf("m must be an integer between 0 and 3 GiB")
	}
	if cp == 0 && memory == 0 {
		return fmt.Errorf("no workload selected")
	}
	return nil
}
func main() {
	cp := flag.Float64("cp", 0.15, "target total host CPU fraction; not a performance guarantee")
	mem := flag.Int("m", 3, "fixed resident allocation in GiB; never released dynamically")
	periodic := flag.Duration("c", 0, "disabled compatibility option")
	network := flag.Duration("n", 0, "disabled compatibility option")
	version := flag.Bool("version", false, "print build version")
	flag.Parse()
	if *version {
		fmt.Println(Version, runtime.Version(), runtime.GOARCH)
		return
	}
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected positional arguments")
		os.Exit(2)
	}
	if err := validate(*cp, *mem, *periodic != 0, *network != 0); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	controller.SetWorstPriority()
	fmt.Printf("NeverIdle %s: CPU target=%.2f; fixed memory=%d GiB; networking disabled\n", Version, *cp, *mem)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	if *mem > 0 {
		waste.Memory(*mem)
		fmt.Println("Fixed memory allocation ready")
	}
	if *cp > 0 {
		waste.CPUPercent(*cp)
	}
	<-stop
	fmt.Println("Stopping; allocated memory is returned on process exit")
}
