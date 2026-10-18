# Analysis: DPI Slider Rounding Issue in Web UI

## Issue Description
When viewing the DPI settings for mice (such as the DARK CORE PRO) in the OpenLinkHub Web UI, the values shown for each stage are incorrect (e.g., displaying `700` instead of `720` or `740`, and `800` instead of `760`). However, the Go backend API reports the correct values (e.g., `720`, `740`, `760` respectively).

## Root Cause Analysis
In the HTML template files (specifically [web/darkcorergbproW.html](file:///home/kevin/Templates/OpenLinkHub/web/darkcorergbproW.html) and [web/darkcorergbproseW.html](file:///home/kevin/Templates/OpenLinkHub/web/darkcorergbproseW.html)), the range slider input element is defined with a hardcoded `step="100"`:
```html
<input type="range" class="dpiSlider" id="stage{{ $key }}" name="dpiSlider" min="{{ $device.MinDPI }}" max="{{ $device.MaxDPI }}" value="{{ $pf.Value }}" step="100">
```
When a browser initializes a native range slider (`<input type="range">`), it automatically snaps/rounds the `value` attribute to the nearest allowed step relative to the `min` attribute. With `min="100"` and `step="100"`, the allowed values are multiples of 100 (`100`, `200`, ..., `700`, `800`, etc.).
- `720` DPI snaps to `700` DPI (nearest step).
- `740` DPI snaps to `700` DPI (nearest step).
- `760` DPI snaps to `800` DPI (nearest step).

This browser-side rounding overrides the actual value in the UI's displays and input controls.

## Fix
Change the `step` attribute in the range inputs to `"1"` (or `"10"`/`"50"` depending on sensor capabilities, though `"1"` is ideal for the PAW3392 sensor which supports 1-DPI increments):
```html
<input type="range" class="dpiSlider" id="stage{{ $key }}" name="dpiSlider" min="{{ $device.MinDPI }}" max="{{ $device.MaxDPI }}" value="{{ $pf.Value }}" step="1">
```

This ensures the browser renders the exact value precisely without rounding.
