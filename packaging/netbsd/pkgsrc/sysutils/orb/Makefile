# $NetBSD$

DISTNAME=	Orb-1.0
PKGNAME=	orb-1.0
CATEGORIES=	sysutils
MASTER_SITES=	${MASTER_SITE_GITHUB:=Hamuz-git/}
GITHUB_PROJECT=	Orb
GITHUB_TAG=	v1.0

MAINTAINER=	167613349+Hamuz-git@users.noreply.github.com
HOMEPAGE=	https://github.com/Hamuz-git/Orb
COMMENT=	One command for all your package managers
LICENSE=	gnu-gpl-v3

WRKSRC=		${WRKDIR}/Orb-1.0
GO_BUILD_PATTERN=	./cmd/orb

SUBST_CLASSES+=		gover
SUBST_STAGE.gover=	post-patch
SUBST_MESSAGE.gover=	Lower the Go version required by go.mod
SUBST_FILES.gover=	go.mod
SUBST_SED.gover=	-e 's,^go 1\.27\.3$$,go 1.22,'

.include "../../lang/go/go-module.mk"
.include "../../mk/bsd.pkg.mk"
