// Gives a frame the height of what is in it, and follows it as the window
// changes: a fixed height cuts the content once it wraps.
export function fit(frame, content) {
  const resize = () => {
    frame.style.height = `${content.offsetHeight + frame.offsetHeight - frame.clientHeight}px`;
  };
  new ResizeObserver(resize).observe(content);
  resize();
}
