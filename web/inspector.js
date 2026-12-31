(function () {
  if (window.__DESIGNOBO_INSPECTOR_INITIALIZED__) return;
  window.__DESIGNOBO_INSPECTOR_INITIALIZED__ = true;

  let inspectEnabled = true;

  // Create floating highlight box overlay
  const overlay = document.createElement('div');
  overlay.id = '__designobo_overlay';
  overlay.style.cssText = `
    position: fixed;
    pointer-events: none;
    z-index: 2147483647;
    border: 2px solid #0d99ff;
    border-radius: 3px;
    background: rgba(13, 153, 255, 0.12);
    display: none;
    transition: all 0.04s ease-out;
    box-sizing: border-box;
  `;

  const badge = document.createElement('div');
  badge.id = '__designobo_badge';
  badge.style.cssText = `
    position: absolute;
    bottom: calc(100% + 4px);
    left: -2px;
    background: #0d99ff;
    color: #ffffff;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, monospace;
    font-size: 11px;
    font-weight: 600;
    padding: 2px 7px;
    border-radius: 4px;
    white-space: nowrap;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.4);
    letter-spacing: -0.01em;
  `;
  overlay.appendChild(badge);
  document.documentElement.appendChild(overlay);

  function getUniqueSelector(el) {
    if (!(el instanceof Element)) return '';
    const path = [];
    let current = el;

    while (current && current.nodeType === Node.ELEMENT_NODE) {
      let selector = current.nodeName.toLowerCase();

      if (current.id) {
        selector += '#' + CSS.escape(current.id);
        path.unshift(selector);
        break; // Unique by ID
      } else {
        let sib = current;
        let nth = 1;
        while ((sib = sib.previousElementSibling)) {
          if (sib.nodeName.toLowerCase() === selector) nth++;
        }
        if (nth > 1) {
          selector += ':nth-of-type(' + nth + ')';
        }
      }

      path.unshift(selector);
      current = current.parentElement;
      if (current && current.tagName.toLowerCase() === 'html') break;
    }

    return path.join(' > ');
  }

  function getCleanText(el) {
    const text = (el.innerText || el.textContent || '').trim().replace(/\s+/g, ' ');
    return text.length > 40 ? text.slice(0, 40) + '…' : text;
  }

  window.addEventListener('message', (event) => {
    if (event.data && event.data.type === 'SET_INSPECT_MODE') {
      inspectEnabled = Boolean(event.data.enabled);
      if (!inspectEnabled) {
        overlay.style.display = 'none';
      }
    }
  });

  document.addEventListener(
    'mouseover',
    (e) => {
      if (!inspectEnabled) return;
      const target = e.target;
      if (target === overlay || target === badge || target === document.documentElement || target === document.body) return;

      const rect = target.getBoundingClientRect();
      overlay.style.top = rect.top + 'px';
      overlay.style.left = rect.left + 'px';
      overlay.style.width = rect.width + 'px';
      overlay.style.height = rect.height + 'px';
      overlay.style.display = 'block';

      let label = target.tagName.toLowerCase();
      if (target.id) {
        label += '#' + target.id;
      } else if (target.className && typeof target.className === 'string') {
        const cls = target.className.trim().split(/\s+/)[0];
        if (cls) label += '.' + cls;
      }
      badge.textContent = label;
    },
    true
  );

  document.addEventListener(
    'mouseout',
    (e) => {
      if (!inspectEnabled) return;
      if (e.relatedTarget === null || e.relatedTarget === document.documentElement) {
        overlay.style.display = 'none';
      }
    },
    true
  );

  document.addEventListener(
    'click',
    (e) => {
      if (!inspectEnabled) return;
      const target = e.target;
      if (target === overlay || target === badge) return;

      e.preventDefault();
      e.stopPropagation();

      // Flash element outline
      overlay.style.background = 'rgba(13, 153, 255, 0.35)';
      setTimeout(() => {
        overlay.style.background = 'rgba(13, 153, 255, 0.12)';
      }, 180);

      const selector = getUniqueSelector(target);
      const tag = target.tagName.toLowerCase();
      const text = getCleanText(target);
      const projectID = window.__DESIGNOBO_PROJECT_ID__ || '';
      const screenName = window.__DESIGNOBO_SCREEN_NAME__ || 'screen.html';

      const formattedReference = projectID
        ? `designobo project: ${projectID}\nscreen: ${screenName}\nelement: ${selector}\ntag: <${tag}>\nlabel: "${text}"`
        : `designobo screen: ${screenName}\nelement: ${selector}\ntag: <${tag}>\nlabel: "${text}"`;

      window.parent.postMessage(
        {
          type: 'DESIGNOBO_ELEMENT_PICKED',
          project: projectID,
          screen: screenName,
          selector: selector,
          tag: tag,
          text: text,
          reference: formattedReference,
        },
        '*'
      );
    },
    true
  );
})();
