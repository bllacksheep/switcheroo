.PHONY: clean all

all: sw

sw: main.go; go build -o sw *.go

clean:
	rm -rf sw


