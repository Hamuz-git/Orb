PORTNAME=	orb
DISTVERSIONPREFIX=	v
DISTVERSION=	1.0
CATEGORIES=	sysutils

MAINTAINER=	167613349+Hamuz-git@users.noreply.github.com
COMMENT=	One command for all your package managers
WWW=		https://github.com/Hamuz-git/Orb

LICENSE=	GPLv3
LICENSE_FILE=	${WRKSRC}/LICENSE

# The v1.0 tag is not valid semver, so it cannot be fetched through the Go
# module proxy: build from the GitHub archive in GOPATH mode instead.
USES=		go:1.22+
GO_PKGNAME=	github.com/Hamuz-git/Orb
GO_TARGET=	./cmd/orb

USE_GITHUB=	yes
GH_ACCOUNT=	Hamuz-git
GH_PROJECT=	Orb
GH_TAGNAME=	v1.0
WRKSRC=		${WRKDIR}/Orb-${DISTVERSION}

PLIST_FILES=	bin/orb

.include <bsd.port.mk>
