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

From v1.6.4, with the graded Mini display adapter, the middle, top and bottom strokes
fade over different ranges of the same PCM envelope. The outer pair still
lags the inner pair by 80 ms. Each segment's level is relative to the latest
stock clock brightness. With very low auto-brightness fewer steps are visible.
The updated UI keeps the v1.6.3 on/off pattern with an older adapter; the new
adapter also accepts on/off frames. On Mini the adapter update takes effect
after a normal reboot. Do not restart the stock assistant manually.
