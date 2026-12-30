# Using Capacitor in a Web Project

Capacitor fully supports traditional web and Progressive Web Apps. In fact, using Capacitor makes it easy to ship a PWA version of your iOS and Android app store apps with minimal work.

## Browser Support

Capacitor core and plugins build for ES2017. This newer JavaScript syntax is supported in all modern browsers (including those that power PWAs on iOS and Android), but will not work in IE11 without additional JavaScript transformations, e.g. with [Babel](https://babeljs.io).

Plugins with web support will perform feature detection and throw exceptions if a browser does not support a particular Web API.

## Installation

If you're already building with Capacitor for iOS or Android, there are no additional installation steps!

Otherwise, see the [Installation](getting-started-installation.md) guide before continuing.

### Using Capacitor as a Module

Most commonly, apps will be using a framework with a build system that supports importing JavaScript modules. By importing from `@capacitor/core`, or by importing a plugin, the Capacitor JavaScript runtime will be loaded with your app.

### Using Capacitor as a Script Include

This option is no longer available, please, use a JavaScript module bundler.

## Going Live

When you're ready to publish your Progressive Web App and share it with the world, just upload the contents of your web assets directory.

That will contain everything you need to run your app!

---

Contributors · mlynch

[Capacitor source](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/web/index.md) · Adapted for VitePress · [Apache-2.0](/licenses/capacitor.txt)
