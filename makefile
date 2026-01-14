build_dir = ./bin


.PHONY: build
build:
	@mkdir -p ${build_dir}
	CGO_ENABLED=0 go build -o ${build_dir}/mache -ldflags="-s -w" .
