The Darwin mixer and audio queue are from
[MyGo v0.9.0](https://github.com/egoist/mygo/tree/v0.9.0/audio), under the
included MIT license. At the AudioQueue enqueue boundary, route_darwin.go
exposes mixed stereo PCM and the queued frame count to this app. Other
platforms use the original MyGo package.
