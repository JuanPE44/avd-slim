package measure

import "testing"

func TestParsePSFindsEmulatorsAndAVD(t *testing.T) {
	out := `  101 /usr/bin/login -pf juan
21714 /Users/j/Library/Android/sdk/emulator/qemu/darwin-aarch64/qemu-system-aarch64-headless -avd redmi13 -no-window -port 5554
21800 /opt/sdk/emulator/qemu/linux-x86_64/qemu-system-x86_64 @pixel_7 -no-audio
21900 /usr/bin/grep qemu-system
`
	ps := ParsePS(out)
	if len(ps) != 2 || ps[0].PID != 21714 || ps[0].AVD != "redmi13" || ps[1].PID != 21800 || ps[1].AVD != "pixel_7" {
		t.Fatalf("got %+v", ps)
	}
}

func TestParsePSHandlesSpacesInSDKPath(t *testing.T) {
	out := "  777 /Users/John Doe/Library/Android/sdk/emulator/qemu/darwin-aarch64/qemu-system-aarch64-headless -avd Pixel_8 -port 5554\n"
	ps := ParsePS(out)
	if len(ps) != 1 || ps[0].PID != 777 || ps[0].AVD != "Pixel_8" {
		t.Fatalf("got %+v", ps)
	}
}

func TestParseFootprint(t *testing.T) {
	out := "    Footprint: 2215 MB\n    phys_footprint: 4720 MB\n    phys_footprint_peak: 4720 MB\n"
	b, ok := ParseFootprint(out)
	if !ok || b != 4720<<20 {
		t.Fatalf("got %d %v", b, ok)
	}
	if b, ok := ParseFootprint("    phys_footprint: 1.5 GB\n"); !ok || b != 3<<29 {
		t.Fatalf("GB: got %d %v", b, ok)
	}
	if _, ok := ParseFootprint("nothing here"); ok {
		t.Fatal("parsed garbage")
	}
}

func TestParseProcStatus(t *testing.T) {
	out := "Name:\tqemu-system-x86\nVmPeak:\t 9000000 kB\nVmRSS:\t 4194304 kB\n"
	if b, ok := ParseProcStatus(out); !ok || b != 4<<30 {
		t.Fatalf("got %d %v", b, ok)
	}
}

func TestParseCim(t *testing.T) {
	out := "4242\t4294967296\tC:\\Android\\Sdk\\emulator\\qemu\\windows-x86_64\\qemu-system-x86_64.exe -avd Pixel_8 -port 5554\r\n" +
		"bad line\r\n"
	ps := ParseCim(out)
	if len(ps) != 1 || ps[0].PID != 4242 || ps[0].AVD != "Pixel_8" || ps[0].Bytes != 4<<30 || ps[0].Source != "working set" {
		t.Fatalf("got %+v", ps)
	}
}

func TestMemoryColumnMarksMissingReading(t *testing.T) {
	if got := (Process{}).Memory(); got != "unavailable" {
		t.Fatalf("got %q", got)
	}
	if got := (Process{Bytes: 512 << 20, Source: "rss"}).Memory(); got != "512 MB" {
		t.Fatalf("got %q", got)
	}
}

func TestHuman(t *testing.T) {
	for in, want := range map[int64]string{4720 << 20: "4.61 GB", 512 << 20: "512 MB", 2048: "2 KB"} {
		if got := Human(in); got != want {
			t.Errorf("Human(%d) = %q, want %q", in, got, want)
		}
	}
}
