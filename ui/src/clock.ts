// Browsers slow timers in hidden tabs to about one per second. Workers are
// exempt, and their messages still wake the page.
let timer = 0;
self.onmessage = (e: MessageEvent<number>) => {
  clearInterval(timer);
  if (e.data) timer = self.setInterval(() => self.postMessage(0), e.data);
};
