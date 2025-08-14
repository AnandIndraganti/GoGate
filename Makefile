## run: starts demo http services
.PHONY: run-containers
run-containers:
	docker run --rm -d -p 9001:80 --name server1 kennethreitz/httpbin
	docker run --rm -d -p 9002:80 --name server2 kennethreitz/httpbin
	docker run --rm -d -p 9003:80 --name server3 kennethreitz/httpbin
	docker run --rm -d -p 9004:80 --name server4 kennethreitz/httpbin
## stop: stops all demo services
.PHONY: stop-containers
stop-containers:
	docker stop server1
	docker stop server2
	docker stop server3
	docker stop server4
.PHONY: stop-redis
stop-redis:
	docker stop redis
## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'

## run: starts demo http services
.PHONY: run-proxy-server
run-proxy-server:
	go run cmd/main.go
## run: starts redis instance
.PHONY: run-redis
run-redis: 
	docker run --rm -d -p 6379:6379 --name redis redis:latest
## global run
.PHONY: global-run
global-run: run-containers run-redis run-proxy-server
## global stop
.PHONY: global-stop
global-stop: stop-containers stop-redis