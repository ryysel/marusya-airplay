# Stock Mini music VU

Optional feature: `sh install.sh --upgrade --display-vu` from mini-stock.
See [rc.3 installation/reboot/disable instructions](RELEASE_1_6_0_RC3.md).

The rc.4 pattern uses four horizontal middle strokes. Music accents add top
and bottom strokes in mirrored pairs, inner first, outer 80 ms later.
From v1.6.3 the display compares the current PCM RMS with a running mean
(1.2 s), independently of the ring envelope. A steady level rests on the
middle strokes, real accents open the outer rows, and silence fades to blank.
Attack is 45 ms; release is 120 ms, with hysteresis at the segment thresholds.
This is not an FFT. Ring calibration and native auto-brightness are independent.

Native display arbitration is mandatory: no direct hardware fallback.
No loaded adapter means stock clock until the manual reboot.
Ordinary upgrades preserve the display preference; --clock disables.
Owner accepted waveform, clock restoration and flashlight auto-brightness.
