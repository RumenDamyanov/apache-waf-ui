#
# spec file for package apache-waf-ui
#
# Copyright (c) 2026 Rumen Damyanov
# SPDX-License-Identifier: Apache-2.0

%global debug_package %{nil}

Name:           apache-waf-ui
Version:        0.1.0
Release:        1%{?dist}
Summary:        apache-waf-ui service

License:        Apache-2.0
URL:            https://github.com/RumenDamyanov/apache-waf-ui
Source0:        %{name}-%{version}.tar.gz

BuildRequires:  golang >= 1.22
BuildRequires:  make

%if 0%{?suse_version}
Requires(pre):  shadow
%else
Requires(pre):  shadow-utils
%endif

%description
Apache WAF ecosystem service. See project README for details.

%prep
%setup -q

%build
make build VERSION=%{version}

%install
install -D -m 0755 apache-waf-ui %{buildroot}/usr/bin/apache-waf-ui
install -D -m 0644 dist/apache-waf-ui.service %{buildroot}/usr/lib/systemd/system/apache-waf-ui.service
install -D -m 0640 conf/config.example.yaml %{buildroot}/etc/apache-waf-ui/config.yaml

%pre
getent group apache-waf-ui >/dev/null || groupadd -r apache-waf-ui
getent passwd apache-waf-ui >/dev/null || \
    useradd -r -g apache-waf-ui -d / -s /sbin/nologin \
    -c "apache-waf-ui service account" apache-waf-ui
exit 0

%post
%systemd_post apache-waf-ui.service

%preun
%systemd_preun apache-waf-ui.service

%postun
%systemd_postun_with_restart apache-waf-ui.service

%files
/usr/bin/apache-waf-ui
/usr/lib/systemd/system/apache-waf-ui.service
%dir /etc/apache-waf-ui
%config(noreplace) /etc/apache-waf-ui/config.yaml
%license LICENSE.md
%doc README.md

%changelog
* Sat Apr 04 2026 Rumen Damyanov <contact@rumenx.com> - 0.1.0-1
- Initial release
