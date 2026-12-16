# Copyright 1999-2026 Gentoo Authors
# Distributed under the terms of the GNU General Public License v2

EAPI=8

inherit go-module

DESCRIPTION="One command for all your package managers"
HOMEPAGE="https://github.com/Hamuz-git/Orb"
SRC_URI="https://github.com/Hamuz-git/Orb/archive/refs/tags/v${PV}.tar.gz -> ${P}.tar.gz"

LICENSE="GPL-3"
SLOT="0"
KEYWORDS="~amd64 ~arm64"

S="${WORKDIR}/Orb-${PV}"

src_prepare() {
	default
	# v1.0 asks for Go 1.27.3, but Orb has no external dependencies and the
	# code compiles with Go 1.22, which is what stable distributions ship.
	sed -i 's/^go 1\.27\.3$/go 1.22/' go.mod || die
}

src_compile() {
	CGO_ENABLED=0 ego build -trimpath -o orb ./cmd/orb
}

src_install() {
	dobin orb
	dodoc README.md
}
