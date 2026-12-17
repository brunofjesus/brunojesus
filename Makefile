TMP_DIR := tmp

.PHONY: cv-update generate serve docker-build docker-run fmt tidy test clean

## cv-update: generate the CV PDF from cv.md using md2pdf (https://github.com/brunofjesus/md2pdf)
cv-update:
	go tool md2pdf -f -i ./static/assets/cv.md -o ./static/assets/cv.pdf \
		--theme ./static/assets/cv_theme.json \
		--title "Bruno Jesus - CV"

## generate: regenerate templ code and the static site into gen/
generate: cv-update
	go tool templ generate
	go run ./cmd/generator

## serve: generate the site and serve gen/ with nginx on :8042 (re-run to refresh)
serve: generate
	docker run --rm -p 8042:8080 \
		-v $(CURDIR)/nginx.conf:/etc/nginx/conf.d/default.conf:ro \
		-v $(CURDIR)/gen:/usr/share/nginx/html:ro \
		nginx/nginx-unprivileged:alpine

## docker-build: build the nginx image
docker-build:
	docker build -t brunojesus .

## docker-run: build and run the image via compose
docker-run:
	docker compose up --build

## fmt: format templ files and Go code
fmt:
	go tool templ fmt .
	go fmt ./...

## tidy: sync go.mod / go.sum
tidy:
	go mod tidy

## test: run the test suite
test:
	go test ./...

## clean: remove build artifacts
clean:
	rm -rf $(TMP_DIR) gen
