# SPDX-FileCopyrightText: Contributors to the Gardener project
#
# SPDX-License-Identifier: Apache-2.0

TOOLS_BIN_DIR				:= $(DRUIDCTL_MODULE_TOOLS_DIR)/bin
GOLANGCI_LINT				:= $(TOOLS_BIN_DIR)/golangci-lint
GOIMPORTS					:= $(TOOLS_BIN_DIR)/goimports
GOIMPORTS_REVISER			:= $(TOOLS_BIN_DIR)/goimports-reviser
GOSEC						:= $(TOOLS_BIN_DIR)/gosec

# Tool versions
# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
GOLANGCI_LINT_VERSION ?= v2.8.0
# renovate: datasource=go depName=github.com/incu6us/goimports-reviser/v3
GOIMPORTS_REVISER_VERSION ?= v3.9.1
GOIMPORTS_VERSION ?= $(shell go -C $(REPO_ROOT) list -f '{{ .Version }}' -m golang.org/x/tools)
# renovate: datasource=github-releases depName=securego/gosec
GOSEC_VERSION ?= v2.22.2

export TOOLS_BIN_DIR := $(TOOLS_BIN_DIR)
export PATH := $(abspath $(TOOLS_BIN_DIR)):$(PATH)

tool_version_file = $(TOOLS_BIN_DIR)/.version_$(subst $(TOOLS_BIN_DIR)/,,$(1))_$(2)

$(TOOLS_BIN_DIR)/.version_%:
	@version_file=$@; rm -f $${version_file%_*}*
	@mkdir -p $(TOOLS_BIN_DIR)
	@touch $@

.PHONY: clean-tools-bin tools
clean-tools-bin:
	rm -rf $(TOOLS_BIN_DIR)/*

tools: $(GOLANGCI_LINT) $(GOIMPORTS) $(GOIMPORTS_REVISER) $(GOSEC)

$(GOLANGCI_LINT): $(call tool_version_file,$(GOLANGCI_LINT),$(GOLANGCI_LINT_VERSION))
	@# CGO_ENABLED has to be set to 1 in order for golangci-lint to be able to load plugins
	@# see https://github.com/golangci/golangci-lint/issues/1276
	GOBIN=$(abspath $(TOOLS_BIN_DIR)) CGO_ENABLED=1 go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

$(GOIMPORTS): $(call tool_version_file,$(GOIMPORTS),$(GOIMPORTS_VERSION))
	@# Install goimports without mutating this module's go.mod to avoid tidy/build race.
	GOBIN=$(abspath $(TOOLS_BIN_DIR)) go install golang.org/x/tools/cmd/goimports@$(GOIMPORTS_VERSION)

$(GOIMPORTS_REVISER): $(call tool_version_file,$(GOIMPORTS_REVISER),$(GOIMPORTS_REVISER_VERSION))
	GOBIN=$(abspath $(TOOLS_BIN_DIR)) go install github.com/incu6us/goimports-reviser/v3@$(GOIMPORTS_REVISER_VERSION)

$(GOSEC): $(call tool_version_file,$(GOSEC),$(GOSEC_VERSION))
	@GOSEC_VERSION=$(GOSEC_VERSION) $(REPO_ROOT)/hack/tools/install-gosec.sh
