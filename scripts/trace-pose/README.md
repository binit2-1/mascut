# trace-pose

Turns a flat cartoon PNG (black outlines, clear background) into an SVG with named layers, ready for
`mascut character build` and for editing in Figma or Inkscape.

```
python -m venv venv && venv/bin/pip install numpy opencv-python-headless
venv/bin/python trace.py pose.png pose.svg
```

It also needs the program `potrace` (`dnf install potrace`, `apt install potrace`, `brew install potrace`).
One picture of 1342 x 1172 takes about 10 seconds and up to 1.7 GB of memory: do not run many at once.

It was made for one figure: a grey hoodie, dark hair, no face. Colours are in `PALETTE` (what is written) and
`P` (what is looked for); the names of the layers come from colour and place. For another figure change those.
Layers that come after `face` (hair, hands, lines) lie over the face that Mascut draws.
