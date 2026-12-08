Name: tilt-desktop
Version: %{package_version}
Release: %{package_release}
Summary: Local Kubernetes development environment manager
License: LicenseRef-Unspecified
URL: https://github.com/jmeiracorbal/tilt-desktop
BuildArch: x86_64
%global debug_package %{nil}
%global __brp_strip /bin/true

%description
Manage local k3d clusters and Tilt development sessions.

%install
install -D -m 0755 /payload/usr/bin/tilt-desktop %{buildroot}%{_bindir}/tilt-desktop
install -D -m 0644 /payload/usr/share/applications/tilt-desktop.desktop %{buildroot}%{_datadir}/applications/tilt-desktop.desktop
install -D -m 0644 /payload/usr/share/pixmaps/tilt-desktop.png %{buildroot}%{_datadir}/pixmaps/tilt-desktop.png

%files
%{_bindir}/tilt-desktop
%{_datadir}/applications/tilt-desktop.desktop
%{_datadir}/pixmaps/tilt-desktop.png
