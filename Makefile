# TPPV4 targets

ROBOT_DIR   := robot
PILOT_DIR   := pilot
BINARY      := tppv4-robot
ARM_BINARY   := tppv4-robot-arm64


.PHONY: help
help:
	@echo "TPPV4 — available targets"
	@echo ""
	@echo "  Local development:"
	@echo "    build          Build the robot binary ($(BINARY)) for the local machine"
	@echo "    run            Build and run locally (uses NoOp motor/servo drivers)"
	@echo "    test           Run all Go tests"
	@echo "    lint           Run go vet on all packages"
	@echo "    clean          Remove compiled binaries"
	@echo ""
	@echo "  Raspberry Pi deployment (ROBOT_HOST defaults to mattmc@tpp.local):"
	@echo "    rpi-setup      Install system deps and Go on the RPi (first-time only)"
	@echo "    deploy-services Install/enable user systemd services and kiosk scripts"
	@echo "    deploy         Sync source to RPi, build there, and restart the service"
	@echo "    deploy-run     deploy + follow the robot log"
	@echo ""
	@echo "  Linux test machine (LINUX_HOST defaults to mattmc@fuego):"
	@echo "    deploy-src     Sync source to a Linux host, build there, and print run instructions"
	@echo ""
	@echo "  Cross-compilation:"
	@echo "    build-arm      Cross-compile for ARM64 (no CGo — not usable on real hardware)"
	@echo ""
	@echo "Override defaults:  make deploy ROBOT_HOST=pi@192.168.1.100"

# ── Local development ──────────────────────────────────────────────────────────

.PHONY: build
build:
	cd $(ROBOT_DIR) && go build -o ../$(BINARY) ./cmd/robot

.PHONY: run
run: build
	./$(BINARY)

.PHONY: test
test:
	cd $(ROBOT_DIR) && go test ./...

.PHONY: lint
lint:
	cd $(ROBOT_DIR) && go vet ./...

# ── Deploy source + build on Linux test machine ───────────────────────────────
# Requires Go to be installed on the remote machine.
# Usage:  make deploy-src LINUX_HOST=user@192.168.1.50

LINUX_HOST ?= mattmc@fuego
LINUX_DIR  := ~/tppv4

.PHONY: deploy-src
deploy-src:
	ssh $(LINUX_HOST) "mkdir -p $(LINUX_DIR)"
	rsync -av --exclude='vendor' --exclude='*.test' \
	  $(ROBOT_DIR)/ $(LINUX_HOST):$(LINUX_DIR)/$(ROBOT_DIR)/
	rsync -av $(PILOT_DIR)/ $(LINUX_HOST):$(LINUX_DIR)/$(PILOT_DIR)/
	ssh $(LINUX_HOST) "cd $(LINUX_DIR)/$(ROBOT_DIR) && go build -o ../tppv4-robot ./cmd/robot && echo 'Build OK'"
	@echo ""
	@echo "Run on $(LINUX_HOST):"
	@echo "  ssh $(LINUX_HOST)"
	@echo "  cd $(LINUX_DIR) && MAESTRO_PORT=none ./tppv4-robot"

# ── Cross-compile for Raspberry Pi (ARM64, no CGo) ────────────────────────────
# NOTE: CGo dependencies (libvpx, opus, malgo) require building on the RPi itself.
# Use the deploy / rpi-setup targets below for real deployments.

.PHONY: build-arm
build-arm:
	cd $(ROBOT_DIR) && GOOS=linux GOARCH=arm64 go build -o ../$(ARM_BINARY) ./cmd/robot

# ── Raspberry Pi ──────────────────────────────────────────────────────────────
# tpp.local / 192.168.1.228 — ARM64 Raspberry Pi 4B
# First-time setup:  make rpi-setup
# Install services:   make deploy-services
# Deploy + run:      make deploy
#                    make deploy-run   (deploys then attaches to the process)

ROBOT_HOST ?= mattmc@tpp.local
REMOTE_DIR := ~/tppv4
GO_VER     := 1.26.3

.PHONY: rpi-setup
rpi-setup:
	@echo "==> Installing system dependencies on $(ROBOT_HOST) ..."
	ssh $(ROBOT_HOST) "sudo apt-get update && sudo apt-get install -y libvpx-dev libasound2-dev ffmpeg"
	@echo "==> Installing Go $(GO_VER) on $(ROBOT_HOST) ..."
	ssh $(ROBOT_HOST) " \
	  curl -fsSL https://go.dev/dl/go$(GO_VER).linux-arm64.tar.gz | sudo tar -C /usr/local -xz && \
	  grep -q '/usr/local/go/bin' ~/.profile || echo 'export PATH=\$$PATH:/usr/local/go/bin' >> ~/.profile && \
	  grep -q '/usr/local/go/bin' ~/.bashrc  || echo 'export PATH=\$$PATH:/usr/local/go/bin' >> ~/.bashrc"
	@echo ""
	@echo "==> Setup complete on $(ROBOT_HOST)."
	@echo "    Run 'make deploy' to sync source and build."

.PHONY: deploy-services
deploy-services:
	@echo "==> Installing user services, kiosk scripts and audio config on $(ROBOT_HOST) ..."
	ssh $(ROBOT_HOST) "mkdir -p $(REMOTE_DIR)/deploy"
	rsync -a --delete deploy/ $(ROBOT_HOST):$(REMOTE_DIR)/deploy/
	ssh $(ROBOT_HOST) "cd $(REMOTE_DIR)/deploy && \
	  install -Dm755 bin/tppv4-kiosk ~/.local/bin/tppv4-kiosk && \
	  install -Dm755 bin/tppv4-kiosk-postcheck ~/.local/bin/tppv4-kiosk-postcheck && \
	  install -Dm644 systemd/user/tppv4-robot.service ~/.config/systemd/user/tppv4-robot.service && \
	  install -Dm644 systemd/user/tppv4-kiosk.service ~/.config/systemd/user/tppv4-kiosk.service && \
	  install -Dm644 pipewire/90-tpp-hdmi.conf ~/.config/pipewire/pipewire.conf.d/90-tpp-hdmi.conf"
	ssh $(ROBOT_HOST) "cmp -s $(REMOTE_DIR)/deploy/udev/70-tpp-maestro.rules /etc/udev/rules.d/70-tpp-maestro.rules || \
	  { sudo install -m644 $(REMOTE_DIR)/deploy/udev/70-tpp-maestro.rules /etc/udev/rules.d/ && sudo udevadm control --reload; }"
	ssh $(ROBOT_HOST) "loginctl show-user \$$USER -p Linger | grep -q yes || sudo loginctl enable-linger \$$USER"
	ssh $(ROBOT_HOST) "systemctl --user daemon-reload && systemctl --user enable tppv4-robot.service tppv4-kiosk.service"

# Installs into REMOTE_DIR, the directory the services run from. Private files
# there (config.yaml, robot.env) are never overwritten.
.PHONY: deploy
deploy: deploy-services
	@echo "==> Syncing source to $(ROBOT_HOST):$(REMOTE_DIR) ..."
	rsync -a --delete --exclude='vendor' --exclude='config.yaml' --exclude='*.test' \
	  $(ROBOT_DIR)/ $(ROBOT_HOST):$(REMOTE_DIR)/$(ROBOT_DIR)/
	rsync -a --delete $(PILOT_DIR)/ $(ROBOT_HOST):$(REMOTE_DIR)/$(PILOT_DIR)/
	ssh $(ROBOT_HOST) "test -e $(REMOTE_DIR)/robot.env || install -m600 $(REMOTE_DIR)/deploy/bench.env $(REMOTE_DIR)/robot.env"
	@echo "==> Building on RPi ..."
	ssh $(ROBOT_HOST) "cd $(REMOTE_DIR)/$(ROBOT_DIR) && \
	  /usr/local/go/bin/go build -o ../$(BINARY).new ./cmd/robot && cd .. && \
	  { test ! -e $(BINARY) || cp -p $(BINARY) $(BINARY).previous; } && mv $(BINARY).new $(BINARY)"
	ssh $(ROBOT_HOST) "systemctl --user restart tppv4-robot tppv4-kiosk && sleep 3 && \
	  systemctl --user is-active tppv4-robot tppv4-kiosk && curl -fsS -o /dev/null http://localhost:8080/"
	@echo "Deployed to $(ROBOT_HOST)."

.PHONY: deploy-run
deploy-run: deploy
	ssh -t $(ROBOT_HOST) "journalctl _SYSTEMD_USER_UNIT=tppv4-robot.service -f"

.PHONY: clean
clean:
	rm -f $(BINARY) $(ARM_BINARY)
