# Nexss Desktop

<small>Nexss Flow 🌀 ready</small>

Generic desktop primitives with an optional Nexss Flow adapter. The public module is `github.com/nexssp/desktop`; its adapter provides native file/folder pickers and a Chromium app-window action. The proposed `v0.4.7` release adds `nexss.desktop.open_app_window` and is not published yet.

## Install and use

After the proposed release is published, add the core module with:

```sh
go get github.com/nexssp/desktop@v0.4.7
```

An NFlow project loads the optional adapter with `@require github.com/nexssp/desktop/nexssflow@v0.4.7`. The `nexss.desktop.open_app_window` action accepts an absolute HTTP(S) `url`, opens a visible Chromium app window, and remains active until the user closes it. Chrome or Chromium must be installed and discoverable on Windows, macOS, or Linux.
