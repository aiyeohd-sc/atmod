Name: atmod
Version: v0.4.0
Release: 1%{?dist}
Summary: CLI tool for editing music metadata

License: MIT-0
BuildArch: x86_64
Source0: atmod
Source1: default.json

%description
Audio metadata tool written in Go.

%install
mkdir -p %{buildroot}%{_bindir}
install -m 755 atmod %{buildroot}%{_bindir}/atmod

mkdir -p %{buildroot}%{_datadir}/atmod
install -m 644 default.json %{buildroot}%{_datadir}/atmod/default.json

%files
%{_bindir}/atmod
%{_datadir}/atmod/default.json
