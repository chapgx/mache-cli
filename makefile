build_dir = ./bin


.PHONY: build
build:
	@wsl mkdir -p ${build_dir}
	@go build -o ${build_dir}/mache.exe .
