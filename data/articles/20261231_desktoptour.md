---
Title: A tour through my desktop - 10 years later
Date: Thu, 31 Dec 2026 14:30:00 +0000
---

Exactly 10 years ago I wrote a post about how my desktop looked. You can
see that post [here](20161231_desktoptour).

Over the last 10 years I've used multiple Linux distributions, and at one
point I even used macOS as my main OS when I switched to a Mac Mini M1. But
even with those detours I always went back to Arch Linux with i3.

Later on, I moved to Wayland and [sway](https://swaywm.org/). It took a bit of
work to get screen sharing and multiple monitor mirroring working, but
eventually I was able to sort that out and I've been with that setup for years
now across multiple machines.

The screenshots and software listed in this article refer to my main machine,
a Framework Laptop 13.

## This is what a clean workspace looks like now

![Clean workspace, dark mode (Catppuccin Frappé)](/assets/media/20261231_desktoptour/clean-dark.png)
![Clean workspace, light mode (Catppuccin Latte)](/assets/media/20261231_desktoptour/clean-light.png)

It's still simple: the desktop and most applications use the
[Catppuccin](https://catppuccin.com/palette/) theme, more specifically the
Frappé variant for the dark theme, and Latte for the light one. The font used
everywhere, from the terminal to the desktop, is FiraCode Nerd Font Mono, and
you can find the wallpaper in my
[dotfiles](https://github.com/brunofjesus/dotfiles).

The bar is [waybar](https://github.com/Alexays/Waybar), which looks kind of
similar to the i3bar setup I used back in 2016, and notifications are handled
by [mako](https://github.com/emersion/mako).

## Fake busy

![Workspace with terminal, tmux, yazi, newsboat and weechat (Dark)](/assets/media/20261231_desktoptour/busy-dark.png)
![Workspace with terminal, tmux, yazi, newsboat and weechat (Light)](/assets/media/20261231_desktoptour/busy.png)

Just like 10 years ago, there's a floating window with some details about my
system, only now it's [fastfetch](https://github.com/fastfetch-cli/fastfetch)
instead of screenfetch.

## Software that I use

Unlike before, I now use **bash** as my shell since I see no reason to keep
using **zsh**. The prompt is [starship.rs](https://starship.rs/).

The shell needs a terminal, and for that I rely on
[kitty](https://sw.kovidgoyal.net/kitty/). I know there are more minimal
alternatives out there, but I really like kitty's image protocol, which is
mainly useful when I'm doing some file browsing through the terminal or
editing Markdown files in neovim that reference images and mermaid diagrams.

![Neovim rendering an image through the kitty graphics protocol](/assets/media/20261231_desktoptour/kitty-images.png)

I use [tmux](https://github.com/tmux/tmux) as my multiplexer paired with
[sesh](https://github.com/joshmedeski/sesh) for session management.
I also use [Zellij](https://zellij.dev/) on a machine that I access remotely.
Despite it having sane defaults and awesome floating window support, it lacks
support for displaying images through the kitty graphics protocol, which makes
it a deal-breaker for me to make it my default choice.

![tmux with the sesh session picker](/assets/media/20261231_desktoptour/tmux-sesh.png)

I still use [weechat](https://weechat.org/) for connecting to IRC, which
in turn connects to [znc](https://wiki.znc.in/ZNC) (an IRC bouncer), but I'm
not really that active on IRC.

For RSS reading I rely on [newsboat](https://newsboat.org/) connected to my
[Nextcloud News](https://github.com/nextcloud/news) instance. This setup allows
me to also check my feeds on my phone. It replaced SimpleRSS, an RSS reader that
I created around 10 years ago. I eventually moved away from it since newsboat
does the job just fine and has integration with Nextcloud News.

For file browsing I use [Yazi](https://yazi-rs.github.io/) now, which replaced
Ranger, and it does pretty much everything I need from a file manager. There
are also plenty of plugins for it if you need to extend its functionality. I
also keep PCManFM installed for the rare occasions when I need a GUI.

My text editor that I use for both development and writing in general is now
[neovim](https://neovim.io/), you can find my configuration
[here](https://github.com/brunofjesus/nvim).

My web browser is now [Brave](https://brave.com/). I also try to use
[qutebrowser](https://qutebrowser.org/) sometimes, and I've customized it quite
a bit. I prefer its interface compared to Brave's, but its adblocking
capabilities are not that great and the web nowadays is dangerous and bloated.
So Brave is my default choice, not because qutebrowser is bad, but because the
web kind of sucks now. Brave, on the other hand, I barely customize, other than
the [Dark Reader](https://darkreader.org/) and
[Vimium](https://vimium.github.io/) extensions.

For e-mails I now rely on [Thunderbird](https://www.thunderbird.net/). I used
[Mutt](http://www.mutt.org/) 10 years ago and tried to keep using it, but it
turned out it's not the best for my use case, since most of the e-mails that I
receive are basically HTML pages.

A lot of my workflow revolves around a launcher, and for that I use
[Fuzzel](https://codeberg.org/dnkl/fuzzel), which is lightweight and clean.
I use it to launch applications and scripts. My scripts are also interactive:
when started from the desktop they prompt me through Fuzzel, and when started
from a terminal they fall back to [fzf](https://github.com/junegunn/fzf).

I still rely on a lot of scripts to make my life easier. Actually, I rely on
them more than I did 10 years ago, mainly because AI made it very easy to
produce small scripts quickly. You can find them in the
[scripts](https://github.com/brunofjesus/dotfiles/tree/main/scripts/.scripts)
directory of my dotfiles.

![Fuzzel launcher - List scripts](/assets/media/20261231_desktoptour/fuzzel-scripts.png)
![Fuzzel launcher - Display management](/assets/media/20261231_desktoptour/fuzzel-displays.png)

### Other software that I often use

- [Virt-Manager](https://virt-manager.org/) - For virtual machines
- [Docker](https://www.docker.com/) - For containers
- [Bruno](https://www.usebruno.com/) - As an API client
- [Spotify](https://www.spotify.com) - For music playing
- [mpv](https://mpv.io) - For playing videos (both local and from YouTube)
- [k9s](https://k9scli.io/) - To interact with k8s clusters
- [bluetui](https://github.com/pythops/bluetui) - To manage BT devices, however
  I have my own
  [script](https://github.com/brunofjesus/dotfiles/blob/main/scripts/.scripts/bluetooth_connect.sh)
  to quickly toggle bluetooth connections
- [md2pdf](https://github.com/brunofjesus/md2pdf) - A forked utility that I've
  been maintaining to convert Markdown files to PDF
- [zathura](https://github.com/pwmt/zathura) - As a PDF reader
- [atuin](https://atuin.sh/) - For shell history, integrates nicely with tmux

## Conclusion - What really changed

After some detours, I'm basically back to where I was 10 years ago. The tools
changed, but both the look and feel and the way I interact with the computer
are basically the same.

The bigger change was actually going from X.org to Wayland, but honestly I
don't regret it, and sway is so similar to i3 that I felt right at home.

Some things are different though. weechat is now only used for IRC. 10 years
ago I also relied on software like [bitlbee](https://www.bitlbee.org/) to talk
with friends over Facebook Messenger, but nowadays I don't need that any longer.
For text editing I mostly used vim and some occasional JetBrains IDEs, and
nowadays I rely almost exclusively on neovim. I also explored Gopher briefly
back then, but cgo and w3m are no longer part of my setup.

Sadly, Firefox with vimperator (vim keybindings for the browser) is no longer
an option. qutebrowser comes close, but the web sucks too much without a good
adblocker. This is the part where I feel my setup downgraded.

Who knows how this will look in another 10 years. I hope to see you in 2036!

**Happy new year**

---

All of the setup is in my [dotfiles](https://github.com/brunofjesus/dotfiles).
