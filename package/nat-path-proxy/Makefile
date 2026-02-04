include $(TOPDIR)/rules.mk

PKG_NAME:=nat-path-proxy
PKG_VERSION:=0.1.0
PKG_RELEASE:=1

PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)
PKG_BUILD_DEPENDS:=golang/host

include $(INCLUDE_DIR)/package.mk

# OpenWrt 架构 -> Go GOARCH 映射
GO_ARCH_x86_64:=amd64
GO_ARCH_aarch64:=arm64
GO_ARCH_arm:=arm
GO_ARCH_mips:=mips
GO_ARCH_mipsle:=mipsle
GO_ARCH_mips64:=mips64
GO_ARCH_mips64le:=mips64le

GO_ARCH:=$(GO_ARCH_$(CONFIG_ARCH))

define Package/nat-path-proxy
  SECTION:=net
  CATEGORY:=Network
  TITLE:=NAT Path Proxy (HTTP/HTTPS + WebSocket)
  DEPENDS:=+ca-certificates
endef

define Package/nat-path-proxy/description
  A lightweight HTTP/HTTPS reverse proxy written in Go.
  Routes requests based on path: /host-port/path...
  Supports WebSocket upgrades and UCI-based host-to-IP mapping.
endef

define Build/Prepare
	@echo "=== [nat-path-proxy] Build/Prepare ==="
	mkdir -p $(PKG_BUILD_DIR)
	$(CP) ./src/* $(PKG_BUILD_DIR)/
endef

define Build/Compile
	@echo "=== [nat-path-proxy] Build/Compile for $(GO_ARCH) ==="
	export PATH=$(STAGING_DIR_HOSTPKG)/bin:$$PATH; \
	( cd $(PKG_BUILD_DIR)/cmd/nat-path-proxy; \
	  GOOS=linux GOARCH=$(GO_ARCH) CGO_ENABLED=0 \
	  go build -v -ldflags "-s -w -X main.Version=$(PKG_VERSION)" \
	    -o $(PKG_BUILD_DIR)/bin/nat-path-proxy \
	  || { echo "=== Go build failed ==="; exit 1; } \
	)
	@ls -lh $(PKG_BUILD_DIR)/bin/nat-path-proxy
endef

define Package/nat-path-proxy/conffiles
/etc/config/nat-path-proxy
/etc/nat-path-proxy/cert.pem
/etc/nat-path-proxy/key.pem
endef

define Package/nat-path-proxy/install
	@echo "=== [nat-path-proxy] Package/install ==="
	$(INSTALL_DIR) $(1)/usr/bin
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/bin/nat-path-proxy $(1)/usr/bin/nat-path-proxy

	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/etc/config/nat-path-proxy $(1)/etc/config/nat-path-proxy

	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/etc/init.d/nat-path-proxy $(1)/etc/init.d/nat-path-proxy

	$(INSTALL_DIR) $(1)/etc/nat-path-proxy
	$(INSTALL_DATA) ./files/etc/nat-path-proxy/cert.pem $(1)/etc/nat-path-proxy/cert.pem
	$(INSTALL_DATA) ./files/etc/nat-path-proxy/key.pem $(1)/etc/nat-path-proxy/key.pem
endef

$(eval $(call BuildPackage,nat-path-proxy))
