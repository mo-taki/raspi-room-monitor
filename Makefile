RASPI_HOST     := home-rasp
NAGIOS_HOST := home-gmk

RASPI_BIN_DIR  := /usr/local/bin
NAGIOS_BIN_DIR := /usr/lib64/nagios/plugins

.PHONY: build deploy deploy-rasp deploy-nagios clean

build:
	GOOS=linux GOARCH=arm64 go build -o bin/arm64/ ./cmd/check_co2 ./cmd/check_cpu_temp
	GOOS=linux GOARCH=amd64 go build -o bin/amd64/ ./cmd/check_cpu_temp ./cmd/alert_to_line

deploy-rasp: build
	scp bin/arm64/check_co2 bin/arm64/check_cpu_temp $(RASPI_HOST):/tmp/
	ssh -t $(RASPI_HOST) 'sudo install -m 755 /tmp/check_co2 /tmp/check_cpu_temp $(RASPI_BIN_DIR)/ && rm -f /tmp/check_co2 /tmp/check_cpu_temp'

deploy-nagios: build
	scp bin/amd64/check_cpu_temp bin/amd64/alert_to_line $(NAGIOS_HOST):/tmp/
	ssh -t $(NAGIOS_HOST) 'sudo install -m 755 /tmp/check_cpu_temp /tmp/alert_to_line $(NAGIOS_BIN_DIR)/ && rm -f /tmp/check_cpu_temp /tmp/alert_to_line'

deploy: deploy-rasp deploy-nagios

clean:
	rm -rf bin/
