.PHONY: all build run clean

BINARY_NAME=mandelbrot
SOURCE=main.go
OUTPUT_IMAGE=mandelbrot.png

all: build

build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BINARY_NAME) $(SOURCE)

run: build
	@echo "Generating Mandelbrot set..."
	@./$(BINARY_NAME)

clean:
	@echo "Cleaning up..."
	@rm -f $(BINARY_NAME) $(OUTPUT_IMAGE)

rebuild: clean build
