# Orb is a static Go binary. This spec does not compile anything: it repackages
# the release binaries, so the OBS package is the exact binary that was tested
# and published, and the build does not depend on the Go version of the chroot.

%global debug_package %{nil}

Name:           orb
Version:        1.0
# OBS fills in the release number; 0 is the conventional placeholder.
Release:        0
Summary:        One command for all your package managers
License:        GPL-3.0-only
URL:            https://github.com/Hamuz-git/Orb
Source0:        orb_linux_amd64.tar.gz
Source1:        orb_linux_arm64.tar.gz

ExclusiveArch:  x86_64 aarch64
Recommends:     glow
BuildRequires:  coreutils
BuildRequires:  gzip

%description
Orb unifies the commands of many package managers under one command line
interface. Say what you want to do, and Orb picks the right manager and
builds the right command, with familiar syntax and smarter behavior.

%prep
%setup -q -c -T
%ifarch aarch64
echo "0d8c8faa3b518bb92558032133f7e69f0792afebcd02856c96450de339801a38  %{SOURCE1}" | sha256sum -c -
tar -xzf %{SOURCE1}
%else
echo "a531f33569974149b14caee701802c77bc17ff5e61b91b742b588809e08e8913  %{SOURCE0}" | sha256sum -c -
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
* Wed Dec 16 2026 Hamuz-git <167613349+Hamuz-git@users.noreply.github.com> - 1.0-0
- Initial package, repackaged from the v1.0 release binaries
