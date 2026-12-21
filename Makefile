.PHONY: up down proto test test-race

up:
	docker compose up -d --wait

# we use -v for docker compose down to remove volumes as well, so that we can start with a clean slate
down: 
	docker compose down -v 

proto:
	buf lint
	buf generate

# this is called pattern rule in makefile
# % is the wildcard in makefile, it matches any target name, for example, if you run `make run-server` or `make run-client`, % here represents `server` or `client` respectively.
# $. is the automatic variable that represents the stem matched by the % in the target name, so if you run `make run-server`, $@ will be `run-server` and $* will be `server`.
run-%:
	mkdir -p bin
	go build -o bin/$* ./cmd/$*
	exec bin/$*

# go will look for test files ending with _test.go and run the tests defined in those files. The ./... means to look for test files in the current directory and all subdirectories. 
test:
	go test ./...

test-race:
	go test	-race ./...