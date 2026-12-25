document.documentElement.classList.add('js');

(function () {
  'use strict';

  var TERMINAL_LINES = [
    '$ wails3 build',
    '  \u2192 generating windows assets',
    '  \u2192 compiling panda-editor (Go \u00b7 FluidUI GPU)',
    '  \u2713 bin/panda-editor.exe ready',
    '$ panda .',
    '  opened workspace \u00b7 Graphite & Sage'
  ];
  var TERMINAL_TEXT = TERMINAL_LINES.join('\n');
  var FINE_POINTER = '(prefers-reduced-motion: no-preference) and (hover: hover) and (pointer: fine)';

  var motion = {
    enabled: false,
    gsap: null,
    ScrollTrigger: null
  };

  function $(selector, context) {
    return (context || document).querySelector(selector);
  }

  function $$(selector, context) {
    return Array.prototype.slice.call((context || document).querySelectorAll(selector));
  }

  function clamp(value, min, max) {
    return Math.min(max, Math.max(min, value));
  }

  function collapseText(value) {
    return String(value == null ? '' : value).replace(/\s+/g, ' ').trim();
  }

  function forceVisible(el) {
    if (!el || !el.style) return;
    el.style.opacity = '1';
    el.style.visibility = 'visible';
    el.style.transform = 'none';
    el.style.translate = 'none';
    el.style.rotate = 'none';
    el.style.scale = 'none';
  }

  function getTerminalElements() {
    var workbench = document.getElementById('workbench');
    var card = (workbench && $('.terminal-card', workbench)) || $('.terminal-card');
    return {
      card: card,
      type: (card && $('#terminal-type', card)) || document.getElementById('terminal-type'),
      cursor: (card && $('.terminal-cursor', card)) || $('.terminal-cursor')
    };
  }

  function getArchitectureElements() {
    var container = document.getElementById('architecture');
    return {
      container: container,
      lines: container ? $$('.arch-line', container) : $$('.arch-line'),
      nodes: container ? $$('.arch-node', container) : $$('.arch-node')
    };
  }

  function getLineLength(line) {
    try {
      if (line && typeof line.getTotalLength === 'function') {
        var length = line.getTotalLength();
        if (isFinite(length) && length > 0) return length;
      }
    } catch (err) {
      /* fall through to the fixed fallback */
    }
    return 600;
  }

  function fillTerminalStatic() {
    var terminal = getTerminalElements();
    if (terminal.type) terminal.type.textContent = TERMINAL_TEXT;
    if (terminal.cursor) {
      terminal.cursor.style.opacity = '1';
      terminal.cursor.style.visibility = 'visible';
    }
  }

  function resetArchitectureStatic() {
    var arch = getArchitectureElements();
    arch.lines.forEach(function (line) {
      var length = getLineLength(line);
      line.style.strokeDasharray = String(length);
      line.style.strokeDashoffset = '0';
      line.style.opacity = '1';
      line.style.visibility = 'visible';
    });
    arch.nodes.forEach(forceVisible);
  }

  function showReducedStatic() {
    [
      '[data-reveal]',
      '.hero-title .line-inner',
      '.eyebrow',
      '.hero-lede',
      '.hero-actions',
      '.hero-meta li',
      '.hero-stage',
      '.app-frame',
      '.panda-peek',
      '.float-tag'
    ].forEach(function (selector) {
      $$(selector).forEach(forceVisible);
    });

    fillTerminalStatic();
    resetArchitectureStatic();
  }

  function pulseRow(row) {
    if (!row || !motion.enabled || !motion.gsap) return;
    var gsap = motion.gsap;
    gsap.killTweensOf(row, 'backgroundColor');
    gsap.fromTo(
      row,
      { backgroundColor: 'rgba(155, 203, 153, 0.28)' },
      {
        backgroundColor: 'rgba(155, 203, 153, 0)',
        duration: 0.5,
        ease: 'power2.out',
        clearProps: 'backgroundColor'
      }
    );
  }

  function pulsePaletteDemo(demo) {
    if (!demo || !motion.enabled || !motion.gsap) return;
    var gsap = motion.gsap;
    gsap.killTweensOf(demo, 'boxShadow');
    gsap.fromTo(
      demo,
      { boxShadow: '0 0 0 0 rgba(155, 203, 153, 0.6)' },
      {
        boxShadow: '0 0 0 18px rgba(155, 203, 153, 0)',
        duration: 0.75,
        ease: 'power2.out',
        clearProps: 'boxShadow'
      }
    );
  }

  /* ----------------------------------------------------------------------- */
  /* Header, scroll progress, and mobile navigation (work in every mode)     */
  /* ----------------------------------------------------------------------- */

  function initHeaderScroll() {
    var header = $('.site-header');
    var progress = $('#scroll-progress');
    if (!header && !progress) return;

    if (progress) progress.style.transformOrigin = 'left center';

    function update() {
      var scrollTop = window.pageYOffset || document.documentElement.scrollTop || document.body.scrollTop || 0;
      var doc = document.documentElement;
      var body = document.body;

      if (header) header.classList.toggle('is-scrolled', scrollTop > 24);

      if (progress) {
        var scrollHeight = Math.max(doc.scrollHeight, body ? body.scrollHeight : 0);
        var maxScroll = scrollHeight - window.innerHeight;
        var ratio = maxScroll > 0 ? clamp(scrollTop / maxScroll, 0, 1) : 0;
        progress.style.transform = 'scaleX(' + ratio.toFixed(5) + ')';
      }
    }

    window.addEventListener('scroll', update, { passive: true });
    window.addEventListener('resize', update, { passive: true });
    window.addEventListener('load', update, { once: true });
    update();
  }

  function initMobileNav() {
    var toggle = $('.nav-toggle');
    var nav = $('#site-nav');
    if (!toggle || !nav) return;

    function isOpen() {
      return nav.classList.contains('is-open');
    }

    function openNav() {
      nav.classList.add('is-open');
      toggle.classList.add('is-open');
      toggle.setAttribute('aria-expanded', 'true');

      var first = $('a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])', nav);
      if (first) {
        window.requestAnimationFrame(function () {
          if (isOpen()) first.focus({ preventScroll: true });
        });
      }
    }

    function closeNav(returnFocus) {
      if (!isOpen()) return;
      nav.classList.remove('is-open');
      toggle.classList.remove('is-open');
      toggle.setAttribute('aria-expanded', 'false');
      if (returnFocus) toggle.focus({ preventScroll: true });
    }

    toggle.setAttribute('aria-expanded', isOpen() ? 'true' : 'false');

    toggle.addEventListener('click', function () {
      if (isOpen()) closeNav(false);
      else openNav();
    });

    nav.addEventListener('click', function (event) {
      var target = event.target;
      var link = target && typeof target.closest === 'function' ? target.closest('a') : null;
      if (link && nav.contains(link)) closeNav(false);
    });

    window.addEventListener('keydown', function (event) {
      if (event.key === 'Escape' && isOpen()) closeNav(true);
    });

    document.addEventListener(
      'pointerdown',
      function (event) {
        if (!isOpen()) return;
        var target = event.target;
        if (nav.contains(target) || toggle.contains(target)) return;
        closeNav(false);
      },
      true
    );
  }

  /* ----------------------------------------------------------------------- */
  /* Command palette demo (works with or without GSAP)                       */
  /* ----------------------------------------------------------------------- */

  function getPaletteTitle(row) {
    var explicit = collapseText(row.getAttribute('data-title'));
    if (explicit) return explicit;

    var titleSelectors = [
      '.palette-title',
      '.palette-label',
      '.palette-name',
      '.palette-command',
      '.palette-row-title',
      '.palette-row-label',
      '.palette-item-title',
      '.palette-item-label',
      '[data-palette-title]'
    ];
    var i;
    for (i = 0; i < titleSelectors.length; i += 1) {
      var el = row.querySelector(titleSelectors[i]);
      if (el) {
        var text = collapseText(el.textContent);
        if (text) return text;
      }
    }

    var clone = row.cloneNode(true);
    $$('kbd, .palette-shortcut, .palette-hint, .palette-key, .palette-category, .palette-cat, [aria-hidden="true"]', clone).forEach(function (node) {
      if (node.parentNode) node.parentNode.removeChild(node);
    });
    var fallback = collapseText(clone.textContent);
    return fallback || collapseText(row.textContent) || 'Command';
  }

  function initPalette() {
    var demo = document.getElementById('palette-demo');
    if (!demo) return;

    var input = document.getElementById('palette-input');
    if (!input) return;

    var status = document.getElementById('palette-status');
    var rows = $$('.palette-row', demo);
    var visibleRows = [];

    function setStatus(text) {
      if (status) status.textContent = text;
    }

    rows.forEach(function (row) {
      if (!row.hasAttribute('role')) row.setAttribute('role', 'option');
      row.setAttribute('aria-selected', 'false');
      row.tabIndex = -1;
    });

    function setActive(index, scrollIntoView) {
      var active = index >= 0 && index < visibleRows.length ? visibleRows[index] : null;

      rows.forEach(function (row) {
        var selected = row === active;
        row.classList.toggle('is-selected', selected);
        row.setAttribute('aria-selected', selected ? 'true' : 'false');
      });

      if (active && scrollIntoView && typeof active.scrollIntoView === 'function') {
        active.scrollIntoView({ block: 'nearest', inline: 'nearest' });
      }
    }

    function getActiveIndex() {
      for (var i = 0; i < visibleRows.length; i += 1) {
        if (visibleRows[i].classList.contains('is-selected')) return i;
      }
      return -1;
    }

    function applyFilter() {
      var query = collapseText(input.value).toLowerCase();
      var terms = query ? query.split(' ') : [];

      var flipState = null;
      var canFlip = motion.enabled && motion.gsap && window.Flip;
      if (canFlip) {
        flipState = window.Flip.getState(rows, { props: 'opacity' });
      }

      visibleRows = [];

      rows.forEach(function (row) {
        var haystack = ((row.textContent || '') + ' ' + (row.getAttribute('data-keywords') || '')).toLowerCase();
        var matches = terms.every(function (term) {
          return haystack.indexOf(term) !== -1;
        });

        row.hidden = !matches;
        row.style.display = matches ? '' : 'none';
        row.tabIndex = matches ? 0 : -1;

        if (matches) {
          visibleRows.push(row);
        } else {
          row.classList.remove('is-selected');
          row.setAttribute('aria-selected', 'false');
        }
      });

      if (canFlip && flipState) {
        window.Flip.from(flipState, {
          duration: 0.34,
          ease: 'power2.out',
          absolute: true,
          stagger: 0.025,
          onEnter: function (els) {
            motion.gsap.fromTo(els, { autoAlpha: 0, y: 8 }, { autoAlpha: 1, y: 0, duration: 0.22, ease: 'power1.out' });
          },
          onLeave: function (els) {
            motion.gsap.to(els, { autoAlpha: 0, y: -6, duration: 0.18, ease: 'power1.in' });
          }
        });
      }

      if (!visibleRows.length) {
        setActive(-1, false);
        setStatus('No matching commands');
        return;
      }

      var activeIndex = getActiveIndex();
      if (activeIndex < 0) activeIndex = 0;
      setActive(activeIndex, false);
      setStatus(visibleRows.length + ' of ' + rows.length + ' commands');
    }

    function moveActive(delta, focusRow) {
      if (!visibleRows.length) return;

      var current = getActiveIndex();
      if (current < 0) current = delta > 0 ? -1 : 0;
      var next = (current + delta + visibleRows.length) % visibleRows.length;
      var row = visibleRows[next];

      setActive(next, false);
      if (row && typeof row.scrollIntoView === 'function') {
        row.scrollIntoView({ block: 'nearest', inline: 'nearest' });
      }
      if (focusRow && row) row.focus({ preventScroll: true });
    }

    function selectRow(row) {
      if (!row || row.hidden || row.style.display === 'none') return;

      var index = visibleRows.indexOf(row);
      if (index < 0) return;

      setActive(index, false);
      var title = getPaletteTitle(row);
      setStatus('Ran: ' + title);
      pulseRow(row);

      try {
        demo.dispatchEvent(new CustomEvent('palette:run', { bubbles: true, detail: { title: title, row: row } }));
      } catch (err) {
        /* CustomEvent is available in every supported browser; ignore exotic cases. */
      }
    }

    rows.forEach(function (row) {
      row.addEventListener('click', function (event) {
        event.preventDefault();
        selectRow(row);
      });

      row.addEventListener('focus', function () {
        if (row.hidden || row.style.display === 'none') return;
        var index = visibleRows.indexOf(row);
        if (index >= 0) setActive(index, false);
      });

      row.addEventListener('keydown', function (event) {
        if (event.isComposing) return;

        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
          event.preventDefault();
          moveActive(event.key === 'ArrowDown' ? 1 : -1, true);
          return;
        }

        if (event.key === 'Enter' || event.key === ' ' || event.key === 'Spacebar') {
          var tag = row.tagName;
          if (tag === 'BUTTON' || tag === 'A') return; // native activation fires click
          event.preventDefault();
          selectRow(row);
          return;
        }

        if (event.key === 'Escape') {
          event.preventDefault();
          input.focus({ preventScroll: true });
          input.value = '';
          applyFilter();
        }
      });
    });

    input.addEventListener('input', applyFilter);
    input.addEventListener('search', applyFilter);

    input.addEventListener('focus', function () {
      applyFilter();
      if (input.value) {
        input.select();
      }
    });

    input.addEventListener('keydown', function (event) {
      if (event.isComposing) return;

      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        event.preventDefault();
        moveActive(event.key === 'ArrowDown' ? 1 : -1, false);
        return;
      }

      if (event.key === 'Enter') {
        event.preventDefault();
        var index = getActiveIndex();
        if (index < 0 && visibleRows.length) index = 0;
        if (index >= 0) selectRow(visibleRows[index]);
        return;
      }

      if (event.key === 'Escape') {
        event.preventDefault();
        input.value = '';
        applyFilter();
      }
    });

    window.addEventListener(
      'keydown',
      function (event) {
        if (event.isComposing) return;
        var key = event.key ? event.key.toLowerCase() : '';
        var isK = key === 'k' || event.code === 'KeyK';
        if (!isK || event.altKey || !(event.ctrlKey || event.metaKey)) return;

        event.preventDefault();
        input.focus({ preventScroll: true });
        applyFilter();
        if (input.value) input.select();
        if (typeof demo.scrollIntoView === 'function') {
          var reduce = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
          demo.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'center' });
        }
        pulsePaletteDemo(demo);
      },
      true
    );

    applyFilter();

    // One-time auto-demo so the Flip transition is visible without the user
    // having to type first. Skipped under reduced motion or if the user is
    // already interacting with the input.
    var reduceMotion = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!reduceMotion) {
      window.setTimeout(function () {
        if (document.activeElement === input) return;
        input.value = 'go';
        input.dispatchEvent(new Event('input', { bubbles: true }));
        window.setTimeout(function () {
          if (document.activeElement === input) return;
          input.value = '';
          input.dispatchEvent(new Event('input', { bubbles: true }));
        }, 1500);
      }, 2200);
    }
  }

  /* ----------------------------------------------------------------------- */
  /* Screenshot gallery (works with or without GSAP)                          */
  /* ----------------------------------------------------------------------- */

  function initGallery() {
    var tabs = $$('.gallery-tab');
    if (!tabs.length) return;

    var image = document.getElementById('gallery-image');
    var titleEl = document.getElementById('gallery-title');
    var captionEl = document.getElementById('gallery-caption');
    var currentTab = null;
    var imageTween = null;

    function canAnimate() {
      return motion.enabled && !!motion.gsap;
    }

    function revealImageIfNeeded() {
      if (!image || !canAnimate()) return;
      if (imageTween && imageTween.isActive()) return;
      image.style.transition = 'none';
      imageTween = motion.gsap.fromTo(
        image,
        { autoAlpha: 0 },
        {
          autoAlpha: 1,
          duration: 0.35,
          ease: 'power1.out',
          overwrite: true,
          clearProps: 'opacity,visibility,transform'
        }
      );
    }

    if (image) {
      image.addEventListener('load', function () {
        image.classList.remove('is-loading', 'is-error');
        image.classList.add('is-loaded');
        revealImageIfNeeded();
      });

      image.addEventListener('error', function () {
        image.classList.remove('is-loading', 'is-loaded');
        image.classList.add('is-error');
        revealImageIfNeeded();
      });
    }

    function selectTab(tab, options) {
      if (!tab) return;
      options = options || {};

      if (tab === currentTab && !options.force) return;
      currentTab = tab;

      tabs.forEach(function (item) {
        var active = item === tab;
        item.classList.toggle('is-active', active);
        item.setAttribute('aria-selected', active ? 'true' : 'false');
        item.tabIndex = active ? 0 : -1;
      });

      var title = tab.getAttribute('data-title') || '';
      var caption = tab.getAttribute('data-caption') || '';
      var src = tab.getAttribute('data-src') || '';

      var panelId = tab.getAttribute('aria-controls');
      var panel = panelId ? document.getElementById(panelId) : document.getElementById('gallery-panel');
      if (panel && tab.id) panel.setAttribute('aria-labelledby', tab.id);

      if (titleEl) titleEl.textContent = title;
      if (captionEl) captionEl.textContent = caption;

      if (image) {
        if (src && image.getAttribute('src') !== src) {
          image.classList.add('is-loading');
          image.classList.remove('is-error', 'is-loaded');
          image.setAttribute('src', src);
          if (!image.complete) image.classList.add('is-loading');
        }

        var alt = tab.getAttribute('data-alt');
        if (alt) image.setAttribute('alt', alt);
        else if (title) image.setAttribute('alt', title + ' \u2014 Panda Editor screenshot');
      }

      if (options.focus) tab.focus({ preventScroll: true });

      var animate = options.animate !== false && canAnimate();

      if (animate) {
        var gsap = motion.gsap;

        if (image) {
          if (imageTween) imageTween.kill();
          // The stylesheet transitions opacity; let GSAP own the transform and fade instead.
          image.style.transition = 'none';
          imageTween = gsap.fromTo(
            image,
            { autoAlpha: 0, scale: 1.03, y: 10 },
            {
              autoAlpha: 1,
              scale: 1,
              y: 0,
              duration: 0.55,
              ease: 'power3.out',
              overwrite: true,
              clearProps: 'opacity,visibility,transform'
            }
          );
        }

        if (titleEl) {
          gsap.fromTo(
            titleEl,
            { autoAlpha: 0, y: 10 },
            {
              autoAlpha: 1,
              y: 0,
              duration: 0.45,
              ease: 'power3.out',
              overwrite: true,
              clearProps: 'opacity,visibility,transform'
            }
          );
        }

        if (captionEl) {
          gsap.fromTo(
            captionEl,
            { autoAlpha: 0, y: 8 },
            {
              autoAlpha: 1,
              y: 0,
              duration: 0.45,
              delay: 0.05,
              ease: 'power3.out',
              overwrite: true,
              clearProps: 'opacity,visibility,transform'
            }
          );
        }
      } else {
        if (image && !image.classList.contains('is-loading')) {
          image.style.opacity = '1';
          image.style.visibility = 'visible';
        }
        if (titleEl) {
          titleEl.style.opacity = '1';
          titleEl.style.visibility = 'visible';
        }
        if (captionEl) {
          captionEl.style.opacity = '1';
          captionEl.style.visibility = 'visible';
        }
      }
    }

    tabs.forEach(function (tab) {
      tab.addEventListener('click', function () {
        selectTab(tab, { animate: true });
      });

      tab.addEventListener('keydown', function (event) {
        var key = event.key;
        var isArrow = key === 'ArrowRight' || key === 'ArrowLeft' || key === 'Home' || key === 'End';

        if (!isArrow) {
          if ((key === 'Enter' || key === ' ' || key === 'Spacebar') && tab.tagName !== 'BUTTON' && tab.tagName !== 'A') {
            event.preventDefault();
            selectTab(tab, { animate: true, focus: true });
          }
          return;
        }

        event.preventDefault();
        var count = tabs.length;
        var current = tabs.indexOf(tab);
        if (current < 0) current = tabs.indexOf(currentTab);
        if (current < 0) current = 0;

        var next = current;
        if (key === 'ArrowRight') next = (current + 1) % count;
        else if (key === 'ArrowLeft') next = (current - 1 + count) % count;
        else if (key === 'Home') next = 0;
        else if (key === 'End') next = count - 1;

        selectTab(tabs[next], { animate: true, focus: true });
      });
    });

    var initial = tabs.filter(function (tab) {
      return tab.classList.contains('is-active');
    })[0] || tabs[0];

    selectTab(initial, { animate: false, force: true });

    // One automatic advance makes the gallery transition visible on first view.
    var reduceMotion = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!reduceMotion && tabs.length > 1) {
      window.setTimeout(function () {
        selectTab(tabs[1], { animate: true });
      }, 4200);
    }
  }

  /* ----------------------------------------------------------------------- */
  /* GSAP motion                                                             */
  /* ----------------------------------------------------------------------- */

  function initHeroIntro(gsap, hero, setHeroIntroDone) {
    function heroAll(selector) {
      if (!hero) return $$(selector);
      var found = $$(selector, hero);
      return found.length ? found : $$(selector);
    }

    var lineInners = heroAll('.hero-title .line-inner');
    var eyebrows = heroAll('.eyebrow');
    var ledes = heroAll('.hero-lede');
    var actions = heroAll('.hero-actions');
    var metaItems = heroAll('.hero-meta li');
    var stages = heroAll('.hero-stage');
    var frames = heroAll('.app-frame');
    var peeks = heroAll('.panda-peek');
    var ribbons = heroAll('.ribbon');
    var tags = heroAll('.float-tag');

    var hasTargets = lineInners.length || eyebrows.length || ledes.length || actions.length || metaItems.length ||
      stages.length || frames.length || peeks.length || ribbons.length || tags.length;

    if (!hasTargets) {
      setHeroIntroDone(true);
      return null;
    }

    setHeroIntroDone(false);

    if (lineInners.length) gsap.set(lineInners, { yPercent: 110 });
    if (eyebrows.length) gsap.set(eyebrows, { y: 18, autoAlpha: 0 });
    if (ledes.length) gsap.set(ledes, { y: 18, autoAlpha: 0 });
    if (actions.length) gsap.set(actions, { y: 18, autoAlpha: 0 });
    if (metaItems.length) gsap.set(metaItems, { y: 14, autoAlpha: 0 });

    if (stages.length) {
      gsap.set(stages, { autoAlpha: 0, scale: 0.96, transformOrigin: '50% 60%' });
    }
    if (frames.length) {
      // The stylesheet transitions transform; let GSAP drive the 3D tilt directly.
      gsap.set(frames, { transitionProperty: 'box-shadow' });
      gsap.set(frames, {
        autoAlpha: 0,
        y: 40,
        rotationX: 8,
        rotationY: -22,
        transformPerspective: 1000,
        transformOrigin: '50% 55%'
      });
    }
    if (peeks.length) {
      gsap.set(peeks, { autoAlpha: 0, y: -30, scale: 0.9, transformOrigin: '50% 80%' });
    }
    var ribbonOpacity = 1;
    if (ribbons.length) {
      var computedRibbonOpacity = parseFloat(window.getComputedStyle(ribbons[0]).opacity);
      if (isFinite(computedRibbonOpacity)) ribbonOpacity = computedRibbonOpacity;
      gsap.set(ribbons, { autoAlpha: 0, scaleX: 0.7 });
    }
    if (tags.length) {
      gsap.set(tags, { autoAlpha: 0, y: 14, scale: 0.82, transformOrigin: '50% 50%' });
    }

    var floatTween = null;
    if (tags.length) {
      floatTween = gsap.to(tags, {
        y: -6,
        duration: 2.4,
        ease: 'sine.inOut',
        yoyo: true,
        repeat: -1,
        stagger: 0.26,
        paused: true
      });
    }

    var intro = gsap.timeline({
      defaults: { ease: 'power3.out' },
      onComplete: function () {
        setHeroIntroDone(true);
        if (floatTween) floatTween.play();
      }
    });

    if (lineInners.length) {
      intro.to(lineInners, { yPercent: 0, duration: 1.05, ease: 'power4.out', stagger: 0.08 }, 0);
    }
    if (eyebrows.length) intro.to(eyebrows, { y: 0, autoAlpha: 1, duration: 0.6 }, 0.15);
    if (ledes.length) intro.to(ledes, { y: 0, autoAlpha: 1, duration: 0.65 }, 0.24);
    if (actions.length) intro.to(actions, { y: 0, autoAlpha: 1, duration: 0.65 }, 0.34);
    if (metaItems.length) intro.to(metaItems, { y: 0, autoAlpha: 1, duration: 0.5, stagger: 0.06 }, 0.44);

    if (stages.length) intro.to(stages, { autoAlpha: 1, scale: 1, duration: 1.0, ease: 'power3.out' }, 0.24);
    if (ribbons.length) {
      intro.to(ribbons, { autoAlpha: ribbonOpacity, scaleX: 1, duration: 0.8, ease: 'power3.out', stagger: 0.06 }, 0.34);
    }
    if (frames.length) {
      intro.to(
        frames,
        { y: 0, autoAlpha: 1, rotationX: 0, rotationY: 0, duration: 1.15, ease: 'power3.out' },
        0.38
      );
    }
    if (peeks.length) {
      intro.to(peeks, { y: 0, autoAlpha: 1, scale: 1, duration: 0.8, ease: 'back.out(1.6)' }, 0.5);
    }
    if (tags.length) {
      intro.to(
        tags,
        { autoAlpha: 1, y: 0, scale: 1, duration: 0.55, ease: 'back.out(1.7)', stagger: 0.12 },
        0.86
      );
    }

    return intro;
  }

  function initScrollReveals(gsap, ScrollTrigger) {
    var allReveals = $$('[data-reveal]');
    var grid = $('.workbench-grid');
    var gridReveals = grid ? $$('[data-reveal]', grid) : [];
    var reveals = allReveals.filter(function (el) {
      return !el.closest('.workbench-grid');
    });

    if (reveals.length) {
      gsap.set(reveals, { y: 28, autoAlpha: 0 });
      ScrollTrigger.batch(reveals, {
        start: 'top 88%',
        once: true,
        onEnter: function (batch) {
          gsap.to(batch, {
            y: 0,
            autoAlpha: 1,
            duration: 0.8,
            ease: 'power3.out',
            stagger: 0.08,
            overwrite: true
          });
        }
      });
    }

    if (grid && gridReveals.length) {
      gsap.set(gridReveals, { y: 28, autoAlpha: 0 });
      ScrollTrigger.create({
        trigger: grid,
        start: 'top 82%',
        once: true,
        onEnter: function () {
          gsap.to(gridReveals, {
            y: 0,
            autoAlpha: 1,
            duration: 0.8,
            ease: 'power3.out',
            stagger: 0.12,
            overwrite: true
          });
        }
      });
    }
  }

  function initTerminalTyping(ScrollTrigger) {
    var terminal = getTerminalElements();
    var typeEl = terminal.type;
    if (!typeEl) return null;

    if (!terminal.card) {
      fillTerminalStatic();
      return null;
    }

    typeEl.textContent = '';

    var chars = Array.from(TERMINAL_TEXT);
    var interval = 18;
    var started = false;
    var rafId = 0;

    function type() {
      if (started) return;
      started = true;

      var index = 0;
      var last = 0;
      var accumulated = 0;

      function step(now) {
        if (!last) last = now;
        var delta = now - last;
        last = now;
        if (delta > 120) delta = 120;
        accumulated += delta;

        var changed = false;
        while (accumulated >= interval && index < chars.length) {
          accumulated -= interval;
          index += 1;
          changed = true;
        }

        if (changed) typeEl.textContent = chars.slice(0, index).join('');

        if (index < chars.length) {
          rafId = window.requestAnimationFrame(step);
        } else {
          typeEl.textContent = TERMINAL_TEXT;
          rafId = 0;
        }
      }

      rafId = window.requestAnimationFrame(step);
    }

    var trigger = ScrollTrigger.create({
      trigger: terminal.card,
      start: 'top 82%',
      once: true,
      onEnter: type
    });

    return function cleanup() {
      if (rafId) {
        window.cancelAnimationFrame(rafId);
        rafId = 0;
      }
      trigger.kill();
    };
  }

  function initArchitecture(gsap, ScrollTrigger) {
    var arch = getArchitectureElements();
    if (!arch.lines.length && !arch.nodes.length) return;

    arch.lines.forEach(function (line) {
      var length = getLineLength(line);
      gsap.set(line, { strokeDasharray: length, strokeDashoffset: length, autoAlpha: 1 });
    });

    if (arch.nodes.length) {
      gsap.set(arch.nodes, { y: 16, autoAlpha: 0 });
    }

    if (!arch.container) {
      if (arch.lines.length) gsap.set(arch.lines, { strokeDashoffset: 0 });
      if (arch.nodes.length) gsap.set(arch.nodes, { y: 0, autoAlpha: 1 });
      return;
    }

    var timeline = gsap.timeline({ paused: true });

    if (arch.lines.length) {
      timeline.to(arch.lines, {
        strokeDashoffset: 0,
        duration: 1.25,
        ease: 'power2.out',
        stagger: 0.08
      }, 0);
    }

    if (arch.nodes.length) {
      timeline.to(arch.nodes, {
        y: 0,
        autoAlpha: 1,
        duration: 0.6,
        ease: 'power3.out',
        stagger: 0.07
      }, 0.1);
    }

    ScrollTrigger.create({
      trigger: arch.container,
      start: 'top 72%',
      once: true,
      onEnter: function () {
        timeline.play();
      }
    });
  }

  function initNoScrollTriggerFallbacks(gsap) {
    var grid = $('.workbench-grid');
    var gridReveals = grid ? $$('[data-reveal]', grid) : [];
    var reveals = $$('[data-reveal]').filter(function (el) {
      return !el.closest('.workbench-grid');
    });

    if (reveals.length) gsap.set(reveals, { y: 0, autoAlpha: 1 });
    if (gridReveals.length) gsap.set(gridReveals, { y: 0, autoAlpha: 1 });

    fillTerminalStatic();
    resetArchitectureStatic();
  }

  function initPointerParallax(gsap, hero, isHeroIntroDone) {
    if (!hero) return null;

    var frame = $('.app-frame', hero);
    var panda = $('.panda-peek', hero);
    if (!frame && !panda) return null;

    var frameRotateY = frame ? gsap.quickTo(frame, 'rotationY', { duration: 0.6, ease: 'power3.out' }) : null;
    var frameRotateX = frame ? gsap.quickTo(frame, 'rotationX', { duration: 0.6, ease: 'power3.out' }) : null;
    var pandaX = panda ? gsap.quickTo(panda, 'x', { duration: 0.75, ease: 'power3.out' }) : null;
    var pandaY = panda ? gsap.quickTo(panda, 'y', { duration: 0.75, ease: 'power3.out' }) : null;

    function onPointerMove(event) {
      if (event.pointerType && event.pointerType !== 'mouse') return;
      if (!isHeroIntroDone()) return;

      var rect = hero.getBoundingClientRect();
      if (!rect.width || !rect.height) return;

      var nx = clamp(((event.clientX - rect.left) / rect.width - 0.5) * 2, -1, 1);
      var ny = clamp(((event.clientY - rect.top) / rect.height - 0.5) * 2, -1, 1);

      if (frameRotateY) frameRotateY(nx * 5.5);
      if (frameRotateX) frameRotateX(ny * -4.5);
      if (pandaX) pandaX(nx * 11);
      if (pandaY) pandaY(ny * 7);
    }

    function onPointerLeave() {
      if (frameRotateY) frameRotateY(0);
      if (frameRotateX) frameRotateX(0);
      if (pandaX) pandaX(0);
      if (pandaY) pandaY(0);
    }

    hero.addEventListener('pointermove', onPointerMove, { passive: true });
    hero.addEventListener('pointerleave', onPointerLeave, { passive: true });

    return function cleanup() {
      hero.removeEventListener('pointermove', onPointerMove);
      hero.removeEventListener('pointerleave', onPointerLeave);
    };
  }

  function initMagneticButtons(gsap) {
    var buttons = $$('.btn');
    if (!buttons.length) return null;

    var cleanups = [];

    buttons.forEach(function (button) {
      if (button.disabled) return;

      // Keep the button's colour transitions, but let quickTo drive translation directly.
      gsap.set(button, { transitionProperty: 'background-color, color, border-color, box-shadow' });

      var xTo = gsap.quickTo(button, 'x', { duration: 0.4, ease: 'power3.out' });
      var yTo = gsap.quickTo(button, 'y', { duration: 0.4, ease: 'power3.out' });
      var clearTimer = 0;

      function cancelClear() {
        if (!clearTimer) return;
        window.clearTimeout(clearTimer);
        clearTimer = 0;
      }

      function onPointerMove(event) {
        if (event.pointerType && event.pointerType !== 'mouse') return;
        cancelClear();

        var rect = button.getBoundingClientRect();
        if (!rect.width || !rect.height) return;

        var dx = clamp((event.clientX - (rect.left + rect.width / 2)) / (rect.width / 2), -1, 1);
        var dy = clamp((event.clientY - (rect.top + rect.height / 2)) / (rect.height / 2), -1, 1);

        var magnitude = Math.sqrt(dx * dx + dy * dy);
        if (magnitude > 1) {
          dx /= magnitude;
          dy /= magnitude;
        }

        xTo(dx * 4);
        yTo(dy * 4);
      }

      function onPointerLeave() {
        cancelClear();
        xTo(0);
        yTo(0);
        clearTimer = window.setTimeout(function () {
          clearTimer = 0;
          gsap.set(button, { clearProps: 'transform' });
        }, 460);
      }

      button.addEventListener('pointermove', onPointerMove, { passive: true });
      button.addEventListener('pointerleave', onPointerLeave, { passive: true });

      cleanups.push(function () {
        cancelClear();
        button.removeEventListener('pointermove', onPointerMove);
        button.removeEventListener('pointerleave', onPointerLeave);
      });
    });

    return function cleanup() {
      cleanups.forEach(function (fn) {
        fn();
      });
    };
  }

  function init() {
    var gsap = window.gsap;
    var ScrollTrigger = window.ScrollTrigger;
    var reduceQuery = window.matchMedia('(prefers-reduced-motion: reduce)');

    motion.gsap = gsap || null;
    motion.ScrollTrigger = ScrollTrigger || null;
    motion.enabled = !!gsap && !reduceQuery.matches;

    /* These work with no GSAP, with ScrollTrigger unavailable, and in reduced motion. */
    initHeaderScroll();
    initMobileNav();
    initPalette();
    initGallery();

    if (!gsap) {
      document.documentElement.classList.remove('js');
      fillTerminalStatic();
      resetArchitectureStatic();
      return;
    }

    if (ScrollTrigger) gsap.registerPlugin(ScrollTrigger);
    if (window.Flip) gsap.registerPlugin(window.Flip);

    // Keep ScrollTrigger geometry correct after images load (important in
    // editors/live-preview iframes where layout shifts late).
    if (ScrollTrigger) {
      document.querySelectorAll('img').forEach(function (img) {
        if (img.complete) return;
        img.addEventListener('load', function () {
          ScrollTrigger.refresh();
        }, { once: true });
      });
      window.addEventListener('load', function () {
        ScrollTrigger.refresh();
      }, { once: true });
    }
    if (window.Draggable) gsap.registerPlugin(window.Draggable);
    if (window.InertiaPlugin) gsap.registerPlugin(window.InertiaPlugin);
    if (window.Observer) gsap.registerPlugin(window.Observer);

    var hero = document.getElementById('hero');
    var heroIntroDone = true;

    function setHeroIntroDone(value) {
      heroIntroDone = value;
    }

    function isHeroIntroDone() {
      return heroIntroDone;
    }

    var mm = gsap.matchMedia();

    mm.add('(prefers-reduced-motion: reduce)', function () {
      motion.enabled = false;
      showReducedStatic();
      return function () {
        /* nothing to clean up; inline styles are replaced if motion is enabled later */
      };
    });

    mm.add('(prefers-reduced-motion: no-preference)', function () {
      motion.enabled = true;

      var cleanups = [];

      initHeroIntro(gsap, hero, setHeroIntroDone);

      // Safety net: if the hero intro timeline did not play (some browsers
      // fail to auto-play the timeline or revert it), force the elements to
      // their final state with individual tweens after a short delay.
      window.setTimeout(function () {
        if (!motion.enabled || !motion.gsap) return;
        var g = motion.gsap;
        var lines = document.querySelectorAll('.hero-title .line-inner');
        lines.forEach(function (line) {
          if (parseFloat(getComputedStyle(line).opacity) < 0.99 || getComputedStyle(line).transform !== 'none') {
            g.to(line, { yPercent: 0, duration: 0.9, ease: 'power4.out', overwrite: true });
          }
        });
        var stages = document.querySelectorAll('.hero-stage');
        stages.forEach(function (s) {
          if (parseFloat(getComputedStyle(s).opacity) < 0.99) {
            g.to(s, { autoAlpha: 1, scale: 1, duration: 0.8, ease: 'power3.out', overwrite: true });
          }
        });
        var frames = document.querySelectorAll('.app-frame');
        frames.forEach(function (f) {
          if (parseFloat(getComputedStyle(f).opacity) < 0.99) {
            g.to(f, { autoAlpha: 1, y: 0, rotationX: 0, rotationY: 0, duration: 1.0, ease: 'power3.out', overwrite: true });
          }
        });
        var peeks2 = document.querySelectorAll('.panda-peek');
        peeks2.forEach(function (p) {
          if (parseFloat(getComputedStyle(p).opacity) < 0.99) {
            g.to(p, { autoAlpha: 1, y: 0, scale: 1, duration: 0.7, ease: 'back.out(1.6)', overwrite: true });
          }
        });
        var tags = document.querySelectorAll('.float-tag');
        tags.forEach(function (t) {
          if (parseFloat(getComputedStyle(t).opacity) < 0.99) {
            g.to(t, { autoAlpha: 1, y: 0, scale: 1, duration: 0.5, ease: 'back.out(1.7)', overwrite: true });
          }
        });
      }, 1500);

      var peeks = document.querySelectorAll('.panda-peek');
      if (peeks.length) {
        gsap.to(peeks, { y: -14, duration: 2.0, ease: 'sine.inOut', yoyo: true, repeat: -1, delay: 1.0 });
      }

      if (ScrollTrigger) {
        initScrollReveals(gsap, ScrollTrigger);
        var stopTerminal = initTerminalTyping(ScrollTrigger);
        if (stopTerminal) cleanups.push(stopTerminal);
        initArchitecture(gsap, ScrollTrigger);
        var stopDrag = initDraggableHero(gsap, hero);
        if (stopDrag) cleanups.push(stopDrag);
        var stopGallerySwipe = initGalleryObserver(gsap);
        if (stopGallerySwipe) cleanups.push(stopGallerySwipe);

        window.setTimeout(function () {
          if (ScrollTrigger) ScrollTrigger.refresh();
        }, 300);
      } else {
        initNoScrollTriggerFallbacks(gsap);
      }

      function onWindowLoad() {
        if (ScrollTrigger) ScrollTrigger.refresh();
      }

      window.addEventListener('load', onWindowLoad, { once: true });
      cleanups.push(function () {
        window.removeEventListener('load', onWindowLoad);
      });

      // Safety net: if a ScrollTrigger never fires (small iframe, fast scroll,
      // or a browser that swallows the first scroll event), reveal everything
      // instead of leaving sections invisible.
      var revealFallback = window.setTimeout(function () {
        if (!motion.enabled || !motion.gsap) return;
        document.querySelectorAll('[data-reveal]').forEach(function (el) {
          if (parseFloat(getComputedStyle(el).opacity) < 0.98) {
            motion.gsap.to(el, { autoAlpha: 1, y: 0, duration: 0.45, ease: 'power2.out', overwrite: true });
          }
        });
      }, 1800);
      cleanups.push(function () { window.clearTimeout(revealFallback); });

      return function () {
        setHeroIntroDone(true);
        cleanups.forEach(function (fn) {
          fn();
        });
      };
    });

    mm.add(FINE_POINTER, function () {
      return initPointerParallax(gsap, hero, isHeroIntroDone);
    });

    mm.add(FINE_POINTER, function () {
      return initMagneticButtons(gsap);
    });
  }

  function initDraggableHero(gsap, hero) {
    if (!window.Draggable || !hero) return null;
    var frame = hero.querySelector('.app-frame');
    var stage = hero.querySelector('.hero-stage');
    if (!frame || !stage) return null;

    var drag = window.Draggable.create(frame, {
      type: 'x,y',
      bounds: stage,
      inertia: true,
      edgeResistance: 0.82,
      throwResistance: 0.8,
      force3D: true,
      cursor: 'grab',
      activeCursor: 'grabbing',
      onDragStart: function () {
        gsap.killTweensOf(frame, 'x,y');
      },
      onDragEnd: function () {
        /* inertia settles naturally; no state commit needed */
      }
    })[0];

    var keyHandler = function (event) {
      if (!motion.enabled) return;
      var step = event.shiftKey ? 12 : 4;
      if (event.key === 'ArrowLeft') { drag.x -= step; drag.update(true); event.preventDefault(); }
      if (event.key === 'ArrowRight') { drag.x += step; drag.update(true); event.preventDefault(); }
      if (event.key === 'ArrowUp') { drag.y -= step; drag.update(true); event.preventDefault(); }
      if (event.key === 'ArrowDown') { drag.y += step; drag.update(true); event.preventDefault(); }
      if (event.key === 'Escape') { gsap.to(frame, { x: 0, y: 0, duration: 0.45, ease: 'power3.out' }); }
    };

    stage.setAttribute('tabindex', '0');
    stage.setAttribute('aria-label', 'Draggable editor window preview. Use arrow keys to move it, Escape to reset.');
    stage.addEventListener('keydown', keyHandler);

    return function () {
      stage.removeEventListener('keydown', keyHandler);
      if (drag && typeof drag.kill === 'function') drag.kill();
    };
  }

  function initGalleryObserver(gsap) {
    if (!window.Observer) return null;
    var stage = document.querySelector('.gallery-stage');
    var tabs = $$('.gallery-tab');
    if (!stage || !tabs.length) return null;

    function step(direction) {
      var active = tabs.findIndex(function (tab) { return tab.classList.contains('is-active'); });
      if (active < 0) active = 0;
      var next = (active + direction + tabs.length) % tabs.length;
      tabs[next].click();
    }

    var observer = window.Observer.create({
      target: stage,
      type: 'wheel,touch,pointer',
      tolerance: 35,
      preventDefault: false,
      onLeft: function () { step(1); },
      onRight: function () { step(-1); },
      onDown: function () { step(1); },
      onUp: function () { step(-1); }
    });

    return function () {
      if (observer && typeof observer.kill === 'function') observer.kill();
    };
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init, { once: true });
  } else {
    init();
  }
})();
