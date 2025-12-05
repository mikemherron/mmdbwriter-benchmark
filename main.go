package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

var NETWORKS_TO_INSERT uint32 = 128 * 256 * 256

func IPToInt(ip net.IP) uint32 {
	ip = ip.To4()
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func IntToIP(val uint32) net.IP {
	return net.IP{byte(val >> 24), byte(val >> 16), byte(val >> 8), byte(val)}
}

func main() {
	insertTimeStart := time.Now()
	profile := flag.Bool("profile", true, "Enable profiling")
	flag.Parse()

	if *profile {
		preWriteCPU, _ := os.Create("cpu-pre-write.prof")
		err := pprof.StartCPUProfile(preWriteCPU)
		if err != nil {
			log.Fatal(err)
		}
	}

	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType: "MMDBWriter-Benchmark-DB",
		RecordSize:   32,
	})
	if err != nil {
		log.Fatal(err)
	}

	// Write NETWORKS_TO_INSERT networks
	baseVal := IPToInt(net.ParseIP("1.0.0.0"))
	for i := range NETWORKS_TO_INSERT {
		ip := IntToIP(baseVal + i)
		ipNet := &net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)}
		if i%1000 == 0 {
			fmt.Printf("Inserted %d of %d networks\n", i, NETWORKS_TO_INSERT)
		}
		networkData := mmdbtype.Map{
			"somerecord": mmdbtype.Map{
				"somefield1": mmdbtype.String("1122333"),
				"somefield2": mmdbtype.String("2233444"),
				"somefield3": mmdbtype.String("3344555"),
				"somefield4": mmdbtype.String("4455666"),
				"somefield5": mmdbtype.String("5566777"),
			},
			"somerecord2": mmdbtype.Map{
				"somefield1": mmdbtype.String("1122333"),
				"somefield2": mmdbtype.String("2233444"),
				"somefield3": mmdbtype.String("3344555"),
				"somefield4": mmdbtype.String("4455666"),
				"somefield5": mmdbtype.String("5566777"),
			},
			"somerecord3": mmdbtype.Map{
				"somefield1": mmdbtype.String("1122333"),
				"somefield2": mmdbtype.String("2233444"),
				"somefield3": mmdbtype.String("3344555"),
				"somefield4": mmdbtype.String("4455666"),
				"somefield5": mmdbtype.String("5566777"),
			},
			"somerecord4": mmdbtype.Map{
				"ip": mmdbtype.String(ip.String()),
			},
		}

		err = writer.Insert(ipNet, networkData)
		if err != nil {
			log.Fatal(err)
		}
	}

	insertDuration := time.Since(insertTimeStart)

	fmt.Println("writing database...")
	if *profile {
		pprof.StopCPUProfile()

		f, _ := os.Create("mem-pre-write.prof")
		defer f.Close()
		runtime.GC()
		err = pprof.WriteHeapProfile(f)
		if err != nil {
			log.Fatal(err)
		}

		postWriteCPU, _ := os.Create("cpu-post-write.prof")
		err = pprof.StartCPUProfile(postWriteCPU)
		if err != nil {
			log.Fatal(err)
		}
	}

	writeTimeStart := time.Now()

	file, err := os.Create("out.mmdb")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	_, err = writer.WriteTo(file)
	if err != nil {
		log.Fatal(err)
	}

	writeDuration := time.Since(writeTimeStart)
	fmt.Println("Finished")
	fmt.Println("--------------------------------")

	if *profile {
		postWriteMem, _ := os.Create("mem-post-write.prof")
		defer postWriteMem.Close()
		runtime.GC()
		err = pprof.WriteHeapProfile(postWriteMem)
		if err != nil {
			log.Fatal(err)
		}

		pprof.StopCPUProfile()
	}

	log.Println("Insert duration (s):", insertDuration)
	log.Println("Write duration (s):", writeDuration)
	log.Println("Total duration (s):", insertDuration+writeDuration)
}
