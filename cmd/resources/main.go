// Build the Windows icon, version and DPI manifest. Run from the repository root.
package main

import (
	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
	"log"
	"os"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func main() {
	in, e := os.Open("assets/Harbor.ico")
	check(e)
	defer in.Close()
	icon, e := winres.LoadICO(in)
	check(e)
	var r winres.ResourceSet
	check(r.SetIcon(winres.ID(1), icon))
	v := version.Info{FileVersion: [4]uint16{2, 0, 0, 0}, ProductVersion: [4]uint16{2, 0, 0, 0}}
	v.Set(0, version.ProductName, "栖港 Harbor")
	v.Set(0, version.ProductVersion, "2.0.0")
	v.Set(0, version.FileDescription, "栖港 · Harbor")
	r.SetVersionInfo(v)
	r.SetManifest(winres.AppManifest{ExecutionLevel: winres.AsInvoker, DPIAwareness: winres.DPIPerMonitorV2, UseCommonControlsV6: true})
	out, e := os.Create("rsrc_windows_amd64.syso")
	check(e)
	check(r.WriteObject(out, winres.ArchAMD64))
	check(out.Close())
}
