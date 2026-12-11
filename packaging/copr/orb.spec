%global debug_package %{nil}

Name:           orb
Version:        1.0.0
Release:        1%{?dist}
Summary:        One command for all your package managers
License:        GPL-3.0-only
URL:            https://github.com/Hamuz-git/Orb
Source0:        %{url}/archive/refs/tags/v%{version}.tar.gz#/%{name}-%{version}.tar.gz

BuildRequires:  golang
Recommends:     glow

%description
Orb unifies the commands of many package managers under one command line
interface. Say what you want to do, and Orb picks the right manager and
builds the right command, with familiar syntax and smarter behavior.

%prep
%autosetup -n Orb-%{version}

%build
export GOTOOLCHAIN=local
go build -trimpath -o orb ./cmd/orb

%install
install -Dm755 orb %{buildroot}%{_bindir}/orb

%files
%license LICENSE
%doc README.md
%{_bindir}/orb

%changelog
* Tue Dec 08 2026 Hamuz <put your email here> - 1.0.0-1
- Initial package
