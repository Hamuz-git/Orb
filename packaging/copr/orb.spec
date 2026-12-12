# Orb is a static Go binary. This spec does not compile anything: it repackages
# the release binary, so the COPR package is the exact binary that was tested
# and published, and the build does not depend on the Go version of the chroot.

%global debug_package %{nil}

Name:           orb
Version:        1.0
Release:        1%{?dist}
Summary:        One command for all your package managers
License:        GPL-3.0-only
URL:            https://github.com/Hamuz-git/Orb
Source0:        %{url}/releases/download/v%{version}/orb_linux_amd64.tar.gz
Source1:        %{url}/releases/download/v%{version}/orb_linux_arm64.tar.gz

ExclusiveArch:  x86_64 aarch64
Recommends:     glow

%description
Orb unifies the commands of many package managers under one command line
interface. Say what you want to do, and Orb picks the right manager and
builds the right command, with familiar syntax and smarter behavior.

%prep
%setup -q -c -T
%ifarch aarch64
tar -xzf %{SOURCE1}
%else
tar -xzf %{SOURCE0}
%endif

%build
# nothing to build: Orb is a statically linked Go binary

%install
install -Dm755 orb %{buildroot}%{_bindir}/orb
install -Dm644 LICENSE %{buildroot}%{_licensedir}/%{name}/LICENSE
install -Dm644 README.md %{buildroot}%{_docdir}/%{name}/README.md

%files
%license LICENSE
%doc README.md
%{_bindir}/orb

%changelog
* Sat Dec 12 2026 Hamuz-git <167613349+Hamuz-git@users.noreply.github.com> - 1.0-1
- Initial package, repackaged from the v1.0 release binaries
