.PHONY: kicadctl

kicadctl:
	go build -o kicadctl .

library: kicadctl
	./kicadctl generate-base ~/kicad-official/kicad-footprints/ ~/kicad-official/kicad-packages3D/ ./output-base/

simple:
	./kicadctl build ./examples/multi.yml ./output/
	./kicadctl list output/MultiExample.kicad_sym