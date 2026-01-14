build_dir = ./bin
config = dev


.PHONY: build
build:
	@mkdir -p ${build_dir}/${config}
	CGO_ENABLED=0 go build -o ${build_dir}/${config}/mache -ldflags="-s -w" .
