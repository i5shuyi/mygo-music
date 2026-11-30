// The configuration of the app, which `mygo dev` and `mygo build` evaluate with
// Bun, of the command running. The development app (`mygo dev`) opens links of a
// scheme of its own, for the installed app to keep mygo-music:// links.
export default ({ command }: { command: string }) => ({
  name: "MyGo Music AirPlay",
  identifier: "dev.i5shuyi.mygo-music",
  slug: "mygo-music",
  version: "0.1.26",
  out: "build",
  urlSchemes: [command === "dev" ? "mygo-music-airplay-dev" : "mygo-music-airplay"],
  macos: {
    icon: "icon/AppIcon.icon",
    minimumSystemVersion: "13.0",
    infoPlist: {
      NSLocalNetworkUsageDescription: "Discover and play music to the AirPlay speakers you select.",
      NSBonjourServices: ["_airplay._tcp", "_raop._tcp"],
    },
  },
  linux: {
    comment: "A music player for your files and more",
    categories: ["AudioVideo", "Audio", "Player"],
    webview: false,
  },
});
