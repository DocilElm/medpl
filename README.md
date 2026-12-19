# medpl
a work in progress mediaplayer for linux in golang using libvlc

# why create this ?

i wanted to learn a new programming language and chose the path i had no clue where to even begin.
> and yes, that does mean that the code seen here is not and will not be the best neither will the implementations

i would also like to leave this here in case you know of a library that does something similar to what `libvlc` is achieving here but that is technically better than it.

my "rules" for such library are that of:

* have decent support for linux (obviously, although i do want this to be more cross platform but future me problem)
* simple to install/embed i avoided going the GStreamer path for simplicity, it seemed too confusing to have it as my starting library
* is NOT vibecoded

if you so happen to have something that ticks these and is willing to suggest it, please do so by opening an issue and suggesting it there (i am aware of `plaincast` though it has been archived and i have not researched it yet)

# Credits
massive thanks to:
* [DucNg's Blog Post about MPRIS](https://ducng.github.io/posts/mpris/) teaching me how MPRIS works (although not fully done learning this)
* [DucNg's fip-player](https://github.com/DucNg/fip-player) similar to the above but including dbus (still not done learning it either)
* [freedesktop's MPRIS specifications](https://wiki.freedesktop.org/Specifications/mpris-spec/metadata/) helped understand MPRIS a little more
* [freedesktop's MPRIS interface](https://specifications.freedesktop.org/mpris/latest/Player_Interface.html) helped understanding MPRIS implementation itself
* [GodBus's dbus](https://github.com/godbus/dbus) very useful dbus bindings while also having pretty decent usage examples
* [adrg's libvlc-go](https://github.com/adrg/libvlc-go) bindings for libvlc to be able to use them in `go`, has pretty good usage examples as well

# License
medpl is licensed under the [GPL 3.0 License](https://github.com/DocilElm/medpl/blob/main/LICENSE)
