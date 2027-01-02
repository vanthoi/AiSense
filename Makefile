# Uses the RAM-disk build cache when it is mounted.
RAM := /mnt/aisense-ram/gocache
ifneq ($(wildcard $(RAM)),)
export GOCACHE := $(RAM)
endif
export CGO_ENABLED := 0
VERSION := 0.22.8
# One package for every processor, see install.sh. The name stays: installed
# versions look for it.
PKG := aisense-$(VERSION)-linux-amd64

.PHONY: build test e2e package plugin-example i18n
build:
	@rm -f dist/aisense # so that a failed build cannot be taken for a good one
	go build -trimpath -ldflags '-s -w -X main.version=$(VERSION)' -o dist/aisense ./cmd/aisense

test:
	go vet ./...
	go test ./...

# Real kernel test in throwaway network namespaces; needs nft and dnsmasq, not root.
e2e: build
	go build -o dist/pwhash ./test/pwhash
	@for t in e2e guard vpn ipv6 wans samewan site wanback rescue block upnp igmp openvpn ipsec nat advanced usage letsencrypt portal pppoeserver cut update; do (test/$$t.sh > dist/$$t.log 2>&1; echo $$? > dist/$$t.rc) & done; wait; \
	for t in e2e guard vpn ipv6 wans samewan site wanback rescue block upnp igmp openvpn ipsec nat advanced usage letsencrypt portal pppoeserver cut update; do cat dist/$$t.log; done; [ "$$(cat dist/e2e.rc dist/guard.rc dist/vpn.rc dist/ipv6.rc dist/wans.rc dist/samewan.rc dist/site.rc dist/wanback.rc dist/rescue.rc dist/block.rc dist/upnp.rc dist/igmp.rc dist/openvpn.rc dist/ipsec.rc dist/nat.rc dist/advanced.rc dist/usage.rc dist/letsencrypt.rc dist/portal.rc dist/pppoeserver.rc dist/cut.rc dist/update.rc | tr -d '\n')" = 0000000000000000000000 ]

plugin-example: build
	cd dist && ./aisense plugin pack ../examples/plugin-hello

package: build
	rm -rf dist/$(PKG)
	mkdir -p dist/$(PKG)
	cp -r dist/aisense deploy/*.sh deploy/*.service deploy/*.conf README.md README.vi.md SECURITY.md LICENSE LICENSE.vi.md THIRD-PARTY-NOTICES.txt docs dist/$(PKG)/
	cp -r examples dist/$(PKG)/
	GOARCH=arm64 go build -trimpath -ldflags '-s -w -X main.version=$(VERSION)' -o dist/$(PKG)/aisense.arm64 ./cmd/aisense
	# Ubuntu's own packages a new machine lacks, in packages/, so it installs without Internet.
	if ls packages/*.deb >/dev/null 2>&1; then cp -r packages dist/$(PKG)/; else echo "Note: no packages/: this package needs Internet to install"; fi
	tar -C dist -czf dist/$(PKG).tar.gz $(PKG)

# Lists text that has no translation yet; it is shown in English.
i18n:
	@go test -count=1 -v -run TestTranslations ./internal/i18n | grep "not translated" || echo "Everything is translated."

# The files to attach to a release on GitHub (tag v$(VERSION)). Machines only
# install by themselves what is signed with this key: keep a copy of it, and
# never publish it.
RELEASE_KEY ?= $(HOME)/.config/aisense/release.key
release: vuln package
	@# A release without them cannot be installed where there is no Internet yet.
	@ls dist/$(PKG)/packages/*.deb >/dev/null 2>&1 || { echo "packages/ is empty: not releasing"; exit 1; }
	cd dist && sha256sum $(PKG).tar.gz > $(PKG).tar.gz.sha256
	dist/aisense release-sign $(RELEASE_KEY) dist/$(PKG).tar.gz
	@echo "Tag v$(VERSION): attach dist/$(PKG).tar.gz, .tar.gz.sha256 and .tar.gz.sig"

# The files of the plugin repository: every plugin here, packed, and their list.
PLUGIN_URL ?= https://raw.githubusercontent.com/vanthoi/AiSense-Plugins/HEAD
catalog: build
	rm -rf dist/catalog && mkdir -p dist/catalog
	for p in plugins/*/; do (cd dist/catalog && ../aisense plugin pack ../../$$p >/dev/null) || exit 1; done
	dist/aisense plugin catalog dist/catalog $(PLUGIN_URL)
	cp plugins/README.md dist/catalog/

# Known holes in Go and in what we build from; run before every release.
vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
