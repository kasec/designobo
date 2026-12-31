// Designobo — Real-Time Prototype Canvas Client
(function () {
  // State
  let projects = [];
  let currentProject = 'vinyl-sundays';
  let currentOrg = 'all';
  let orgs = [];
  let screens = [];
  let selectedScreen = null;
  let pendingDeleteScreen = null;
  let currentMode = 'inspect'; // 'inspect' | 'interactive'
  let scale = 0.85;
  let panX = 40;
  let panY = 24;
  let isPanning = false;
  let startX = 0;
  let startY = 0;

  // Shell & Sidebar DOM
  const workspace = document.getElementById('workspace');
  const sidebar = document.getElementById('sidebar');
  const sidebarBackdrop = document.getElementById('sidebarBackdrop');
  const btnToggleSidebar = document.getElementById('btnToggleSidebar');
  const btnCloseSidebar = document.getElementById('btnCloseSidebar');
  const btnProjectBreadcrumb = document.getElementById('btnProjectBreadcrumb');
  const activeProjectName = document.getElementById('activeProjectName');
  const activeProjectOrg = document.getElementById('activeProjectOrg');
  const orgChipList = document.getElementById('orgChipList');
  const orgSelect = document.getElementById('orgSelect');
  const projectSelect = document.getElementById('projectSelect');
  const screenNavList = document.getElementById('screenNavList');
  const sidebarScreenCount = document.getElementById('sidebarScreenCount');

  // Canvas & Controls DOM
  const viewport = document.getElementById('canvasViewport');
  const world = document.getElementById('canvasWorld');
  const zoomLabel = document.getElementById('zoomLabel');
  const btnZoomIn = document.getElementById('btnZoomIn');
  const btnZoomOut = document.getElementById('btnZoomOut');
  const btnFitCanvas = document.getElementById('btnFitCanvas');
  const btnResetZoom = document.getElementById('btnResetZoom');
  const sseDot = document.getElementById('sseDot');
  const sseLabel = document.getElementById('sseLabel');
  const sseStatus = document.getElementById('sseStatus');
  const agentActivity = document.getElementById('agentActivity');
  const agentMessage = document.getElementById('agentMessage');
  const btnInspectMode = document.getElementById('btnInspectMode');
  const btnInteractiveMode = document.getElementById('btnInteractiveMode');
  const btnInspectModeMobile = document.getElementById('btnInspectModeMobile');
  const btnInteractiveModeMobile = document.getElementById('btnInteractiveModeMobile');
  const btnThemeToggle = document.getElementById('btnThemeToggle');
  const emptyState = document.getElementById('emptyState');
  const btnEmptyNewScreen = document.getElementById('btnEmptyNewScreen');
  const btnEmptyConnect = document.getElementById('btnEmptyConnect');
  const screenCountLabel = document.getElementById('screenCountLabel');
  const toastContainer = document.getElementById('toastContainer');

  // Agent & MCP Modal
  const connectModal = document.getElementById('connectModal');
  const btnOpenConnectModal = document.getElementById('btnOpenConnectModal');
  const btnCloseConnectModal = document.getElementById('btnCloseConnectModal');
  const projectSourceMeta = document.getElementById('projectSourceMeta');
  const inferMode = document.getElementById('inferMode');
  const inferAppUrl = document.getElementById('inferAppUrl');
  const inferAppUrlGroup = document.getElementById('inferAppUrlGroup');
  const inferSourceDir = document.getElementById('inferSourceDir');
  const inferTargetProject = document.getElementById('inferTargetProject');
  const inferFeatures = document.getElementById('inferFeatures');
  const inferBaselineHint = document.getElementById('inferBaselineHint');
  const inferPromptPreview = document.getElementById('inferPromptPreview');
  const btnCopyInferPrompt = document.getElementById('btnCopyInferPrompt');

  // Project Modals
  const newProjectModal = document.getElementById('newProjectModal');
  const newProjectForm = document.getElementById('newProjectForm');
  const btnCreateProject = document.getElementById('btnCreateProject');
  const btnCloseNewProjectModal = document.getElementById('btnCloseNewProjectModal');
  const btnCancelNewProject = document.getElementById('btnCancelNewProject');
  const inputNewProjectID = document.getElementById('inputNewProjectID');
  const inputNewProjectName = document.getElementById('inputNewProjectName');
  const inputNewProjectOrg = document.getElementById('inputNewProjectOrg');
  const newProjectError = document.getElementById('newProjectError');
  const existingOrgsList = document.getElementById('existingOrgsList');

  const editProjectModal = document.getElementById('editProjectModal');
  const editProjectForm = document.getElementById('editProjectForm');
  const btnEditProject = document.getElementById('btnEditProject');
  const btnCloseEditProjectModal = document.getElementById('btnCloseEditProjectModal');
  const btnCancelEditProject = document.getElementById('btnCancelEditProject');
  const inputEditProjectID = document.getElementById('inputEditProjectID');
  const inputEditProjectName = document.getElementById('inputEditProjectName');
  const inputEditProjectOrg = document.getElementById('inputEditProjectOrg');
  const editProjectError = document.getElementById('editProjectError');

  // Screen Modals
  const newScreenModal = document.getElementById('newScreenModal');
  const newScreenForm = document.getElementById('newScreenForm');
  const btnNewScreen = document.getElementById('btnNewScreen');
  const btnCloseNewScreenModal = document.getElementById('btnCloseNewScreenModal');
  const btnCancelNewScreen = document.getElementById('btnCancelNewScreen');
  const inputScreenName = document.getElementById('inputScreenName');
  const selectTemplate = document.getElementById('selectTemplate');
  const newScreenError = document.getElementById('newScreenError');

  const deleteScreenModal = document.getElementById('deleteScreenModal');
  const btnCloseDeleteScreenModal = document.getElementById('btnCloseDeleteScreenModal');
  const btnCancelDeleteScreen = document.getElementById('btnCancelDeleteScreen');
  const btnConfirmDeleteScreen = document.getElementById('btnConfirmDeleteScreen');
  const deleteScreenName = document.getElementById('deleteScreenName');
  const deleteScreenProject = document.getElementById('deleteScreenProject');

  // History & Snapshots Modal
  const historyModal = document.getElementById('historyModal');
  const btnCloseHistoryModal = document.getElementById('btnCloseHistoryModal');
  const historyScreenName = document.getElementById('historyScreenName');
  const createSnapshotForm = document.getElementById('createSnapshotForm');
  const inputSnapshotLabel = document.getElementById('inputSnapshotLabel');
  const historyCountBadge = document.getElementById('historyCountBadge');
  const historyList = document.getElementById('historyList');
  const historyViewMode = document.getElementById('historyViewMode');
  const historyStageMeta = document.getElementById('historyStageMeta');
  const btnRestoreSnapshot = document.getElementById('btnRestoreSnapshot');
  const btnDeleteSnapshot = document.getElementById('btnDeleteSnapshot');
  const historyEmpty = document.getElementById('historyEmpty');
  const historyPreviewIframe = document.getElementById('historyPreviewIframe');
  const historyComparePane = document.getElementById('historyComparePane');
  const historyCompareLeftLabel = document.getElementById('historyCompareLeftLabel');
  const historyCompareLeft = document.getElementById('historyCompareLeft');
  const historyCompareRight = document.getElementById('historyCompareRight');
  const historyDiffPane = document.getElementById('historyDiffPane');
  const historyDiffSummary = document.getElementById('historyDiffSummary');
  const historyDiffCode = document.getElementById('historyDiffCode');

  let historyTargetScreen = null;
  let historySnapshots = [];
  let selectedSnapshotId = null;
  let currentHistoryView = 'preview';

  const templates = {
    landing: `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Landing Page Demo</title>
  <style>
    *, *::before, *::after { box-sizing: border-box; }
    body { margin: 0; min-block-size: 100dvh; display: flex; flex-direction: column; font-family: system-ui, -apple-system, sans-serif; background: oklch(0.14 0 none); color: oklch(0.95 0 none); }
    header { display: flex; align-items: center; justify-content: space-between; padding: 1.25rem 2rem; border-block-end: 1px solid oklch(0.26 0 none); }
    .brand { font-size: 1.125rem; font-weight: 700; letter-spacing: -0.02em; color: oklch(0.75 0.14 165); }
    nav { display: flex; gap: 1.5rem; font-size: 0.875rem; }
    nav a { color: oklch(0.7 0 none); text-decoration: none; }
    .cta { background: oklch(0.62 0.15 162); color: oklch(0.99 0 none); border: 0; border-radius: 0.5rem; padding: 0.5rem 1rem; font-size: 0.875rem; font-weight: 600; cursor: pointer; }
    main { flex: 1; display: grid; place-content: center; text-align: center; padding: 4rem 1.5rem; max-inline-size: 48rem; margin-inline: auto; }
    h1 { font-size: clamp(2rem, 4vw, 3.25rem); font-weight: 800; letter-spacing: -0.03em; margin: 0 0 1rem; }
    p { font-size: 1.0625rem; color: oklch(0.72 0 none); margin: 0; }
  </style>
</head>
<body>
  <header>
    <div class="brand">BrandPrototype</div>
    <nav>
      <a href="#">Features</a>
      <a href="#">Pricing</a>
      <a href="#">Contact</a>
    </nav>
    <button class="cta" type="button">Get Started</button>
  </header>
  <main>
    <h1>Built from your existing codebase.</h1>
    <p>Use your AI agent to discover screens, capture 1:1 states, and iterate in real time.</p>
  </main>
</body>
</html>`,
    dashboard: `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Dashboard</title>
  <style>
    *, *::before, *::after { box-sizing: border-box; }
    body { margin: 0; min-block-size: 100dvh; padding: 2rem; font-family: system-ui, -apple-system, sans-serif; background: oklch(0.14 0 none); color: oklch(0.95 0 none); }
    h1 { font-size: 1.75rem; font-weight: 700; margin: 0 0 1.25rem; }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr)); gap: 1.25rem; }
    .card { padding: 1.25rem; border-radius: 0.75rem; background: oklch(0.19 0 none); border: 1px solid oklch(0.28 0 none); }
    .label { font-size: 0.75rem; color: oklch(0.7 0 none); }
    .value { font-size: 1.875rem; font-weight: 700; color: oklch(0.75 0.14 165); margin-block-start: 0.5rem; }
  </style>
</head>
<body>
  <h1>Project Dashboard</h1>
  <div class="grid">
    <div class="card">
      <div class="label">Total Leads</div>
      <div class="value">1,280</div>
    </div>
  </div>
</body>
</html>`,
    blank: `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Blank Screen</title>
  <style>
    *, *::before, *::after { box-sizing: border-box; }
    body { margin: 0; min-block-size: 100dvh; display: grid; place-items: center; text-align: center; font-family: system-ui, -apple-system, sans-serif; background: oklch(0.14 0 none); color: oklch(0.95 0 none); }
    h2 { font-size: 1.5rem; font-weight: 600; margin: 0; }
    p { font-size: 0.875rem; color: oklch(0.7 0 none); margin-block-start: 0.5rem; }
  </style>
</head>
<body>
  <div>
    <h2>New Screen</h2>
    <p>Ask your AI agent to populate this view.</p>
  </div>
</body>
</html>`,
  };

  // URL query param check for ?project=... and ?org=...
  const urlParams = new URLSearchParams(window.location.search);
  if (urlParams.has('project')) {
    currentProject = urlParams.get('project');
  }
  if (urlParams.has('org')) {
    currentOrg = urlParams.get('org');
  }

  // =========================================================================
  // 0. Theme & Hideable Sidebar State
  // =========================================================================
  function initTheme() {
    const saved = localStorage.getItem('designobo:theme');
    if (saved === 'light' || saved === 'dark') {
      document.documentElement.dataset.theme = saved;
    }
  }

  function toggleTheme() {
    const current = document.documentElement.dataset.theme;
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    const isCurrentlyDark = current ? current === 'dark' : prefersDark;
    const next = isCurrentlyDark ? 'light' : 'dark';
    document.documentElement.dataset.theme = next;
    localStorage.setItem('designobo:theme', next);
  }

  if (btnThemeToggle) {
    btnThemeToggle.addEventListener('click', toggleTheme);
  }

  function isMobileDrawerMode() {
    return window.matchMedia('(max-width: 900px)').matches;
  }

  function isMobileStackMode() {
    return window.matchMedia('(max-width: 768px)').matches;
  }

  function initSidebarState() {
    const savedCollapsed = localStorage.getItem('designobo:sidebar-collapsed') === 'true';
    if (savedCollapsed && !isMobileDrawerMode()) {
      workspace.classList.add('sidebar-collapsed');
      btnToggleSidebar.setAttribute('aria-expanded', 'false');
    } else if (isMobileDrawerMode()) {
      btnToggleSidebar.setAttribute('aria-expanded', 'false');
    }
  }

  function toggleSidebar(forceOpen) {
    if (isMobileDrawerMode()) {
      const open = typeof forceOpen === 'boolean'
        ? forceOpen
        : !workspace.classList.contains('sidebar-open-mobile');
      workspace.classList.toggle('sidebar-open-mobile', open);
      btnToggleSidebar.setAttribute('aria-expanded', String(open));
      return;
    }
    const collapse = typeof forceOpen === 'boolean'
      ? !forceOpen
      : !workspace.classList.contains('sidebar-collapsed');
    workspace.classList.toggle('sidebar-collapsed', collapse);
    btnToggleSidebar.setAttribute('aria-expanded', String(!collapse));
    localStorage.setItem('designobo:sidebar-collapsed', String(collapse));
  }

  btnToggleSidebar.addEventListener('click', () => toggleSidebar());
  if (btnCloseSidebar) {
    btnCloseSidebar.addEventListener('click', () => toggleSidebar(false));
  }
  if (sidebarBackdrop) {
    sidebarBackdrop.addEventListener('click', () => toggleSidebar(false));
  }
  if (btnProjectBreadcrumb) {
    btnProjectBreadcrumb.addEventListener('click', () => {
      if (isMobileDrawerMode()) {
        toggleSidebar(true);
      } else if (workspace.classList.contains('sidebar-collapsed')) {
        toggleSidebar(true);
      } else {
        projectSelect.focus({ preventScroll: true });
      }
    });
  }

  // Modal Helpers
  function openModal(modal, focusEl) {
    modal.classList.add('open');
    if (focusEl) {
      requestAnimationFrame(() => focusEl.focus({ preventScroll: true }));
    }
  }

  function closeModal(modal) {
    modal.classList.remove('open');
  }

  function closeAllModals() {
    document.querySelectorAll('.modal-overlay.open').forEach((m) => m.classList.remove('open'));
  }

  document.querySelectorAll('.modal-overlay').forEach((overlay) => {
    overlay.addEventListener('click', (e) => {
      if (e.target === overlay) closeModal(overlay);
    });
  });

  // =========================================================================
  // 1. Projects & Organizations Management
  // =========================================================================
  async function loadProjects(autoFit = true) {
    try {
      const [projRes, orgRes] = await Promise.all([
        fetch('/api/projects'),
        fetch('/api/orgs'),
      ]);
      projects = (await projRes.json()) || [];
      orgs = (await orgRes.json()) || [];

      renderOrgControls();
      renderProjectSelect();
      updateActiveProjectBreadcrumb();
      updateUrlProject();
      await loadScreens(autoFit);
    } catch (err) {
      console.error('Failed to load projects/orgs:', err);
    }
  }

  function renderOrgControls() {
    if (orgSelect) {
      orgSelect.innerHTML = '<option value="all">All Orgs</option>';
    }
    if (existingOrgsList) {
      existingOrgsList.innerHTML = '';
    }
    if (orgChipList) {
      orgChipList.innerHTML = '';
      const allBtn = document.createElement('button');
      allBtn.type = 'button';
      allBtn.className = 'org-chip' + (currentOrg === 'all' ? ' active' : '');
      allBtn.textContent = 'All';
      allBtn.setAttribute('role', 'tab');
      allBtn.setAttribute('aria-selected', String(currentOrg === 'all'));
      allBtn.addEventListener('click', () => setOrgFilter('all'));
      orgChipList.appendChild(allBtn);
    }

    orgs.forEach((org) => {
      const isSelected = org.toLowerCase() === currentOrg.toLowerCase();
      if (orgSelect) {
        const opt = document.createElement('option');
        opt.value = org;
        opt.textContent = org;
        if (isSelected) opt.selected = true;
        orgSelect.appendChild(opt);
      }
      if (existingOrgsList) {
        const dlOpt = document.createElement('option');
        dlOpt.value = org;
        existingOrgsList.appendChild(dlOpt);
      }
      if (orgChipList) {
        const chip = document.createElement('button');
        chip.type = 'button';
        chip.className = 'org-chip' + (isSelected ? ' active' : '');
        chip.textContent = org;
        chip.title = org;
        chip.setAttribute('role', 'tab');
        chip.setAttribute('aria-selected', String(isSelected));
        chip.addEventListener('click', () => setOrgFilter(org));
        orgChipList.appendChild(chip);
      }
    });

    if (orgSelect && currentOrg === 'all') {
      orgSelect.value = 'all';
    }
  }

  function setOrgFilter(org) {
    currentOrg = org;
    renderOrgControls();
    renderProjectSelect();
    updateActiveProjectBreadcrumb();
    updateUrlProject();
    loadScreens(true);
  }

  function renderProjectSelect() {
    projectSelect.innerHTML = '';

    const visibleProjects = currentOrg === 'all'
      ? projects
      : projects.filter((p) => (p.org || 'samples').toLowerCase() === currentOrg.toLowerCase());

    if (currentOrg === 'all') {
      const groups = {};
      projects.forEach((p) => {
        const orgName = p.org || 'samples';
        if (!groups[orgName]) groups[orgName] = [];
        groups[orgName].push(p);
      });

      Object.keys(groups).sort().forEach((orgName) => {
        const groupEl = document.createElement('optgroup');
        groupEl.label = orgName;
        groups[orgName]
          .slice()
          .sort((a, b) => (a.name || a.id).localeCompare(b.name || b.id))
          .forEach((p) => {
            const opt = document.createElement('option');
            opt.value = p.id;
            opt.textContent = p.name || p.id;
            if (p.id === currentProject) opt.selected = true;
            groupEl.appendChild(opt);
          });
        projectSelect.appendChild(groupEl);
      });
    } else {
      visibleProjects
        .slice()
        .sort((a, b) => (a.name || a.id).localeCompare(b.name || b.id))
        .forEach((p) => {
          const opt = document.createElement('option');
          opt.value = p.id;
          opt.textContent = p.name || p.id;
          if (p.id === currentProject) opt.selected = true;
          projectSelect.appendChild(opt);
        });
    }

    const hasCurrent = visibleProjects.some((p) => p.id === currentProject);
    if (!hasCurrent && visibleProjects.length > 0) {
      currentProject = visibleProjects[0].id;
      projectSelect.value = currentProject;
    } else if (hasCurrent) {
      projectSelect.value = currentProject;
    }
  }

  function updateActiveProjectBreadcrumb() {
    const cur = projects.find((p) => p.id === currentProject);
    if (activeProjectName) {
      activeProjectName.textContent = cur ? (cur.name || cur.id) : currentProject;
      activeProjectName.title = cur ? (cur.name || cur.id) : currentProject;
    }
    if (activeProjectOrg) {
      activeProjectOrg.textContent = cur && cur.org ? cur.org : '';
      activeProjectOrg.title = cur && cur.org ? cur.org : '';
    }
    renderProjectSourceMeta();
  }

  // =========================================================================
  // 1b. Provenance & Staleness Helpers
  // =========================================================================
  function shortSha(commit) {
    if (!commit) return '';
    return String(commit).trim().slice(0, 7);
  }

  function formatShortDate(iso) {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso).slice(0, 10);
    return d.toISOString().slice(0, 10);
  }

  function commitLinkUrl(src) {
    if (!src || !src.repoUrl || !src.commit) return '';
    if (!/^https?:\/\//i.test(src.repoUrl)) return '';
    return `${src.repoUrl.replace(/\/+$/, '')}/commit/${encodeURIComponent(src.commit)}`;
  }

  function getActiveProjectObj() {
    return projects.find((p) => p.id === currentProject) || null;
  }

  function getProjectLatestCommit() {
    const cur = getActiveProjectObj();
    if (cur && cur.source && cur.source.commit) {
      return cur.source.commit;
    }
    const dated = screens
      .filter((s) => s.source && s.source.commit)
      .slice()
      .sort((a, b) => new Date(b.updatedAt || 0) - new Date(a.updatedAt || 0));
    return dated.length > 0 ? dated[0].source.commit : '';
  }

  function isScreenStale(scr, latestCommit) {
    if (!latestCommit) return false;
    const scrCommit = scr && scr.source && scr.source.commit ? scr.source.commit : '';
    return scrCommit !== latestCommit;
  }

  function formatModeLabel(mode) {
    if (!mode) return '';
    const lc = String(mode).toLowerCase();
    if (lc === 'live-dom') return { label: '1:1', cls: 'mode-live', desc: '1:1 Live DOM Capture' };
    if (lc === 'static-extract') return { label: 'extract', cls: '', desc: 'Static Source Extract' };
    if (lc === 'prototype') return { label: 'proto', cls: '', desc: 'Prototype Mockup' };
    return { label: lc, cls: '', desc: lc };
  }

  function formatSourceTooltip(src, latestCommit) {
    if (!src || (!src.commit && !src.repo && !src.captureMode)) {
      return latestCommit
        ? `No commit recorded (project latest is ${shortSha(latestCommit)})`
        : 'No source commit recorded yet';
    }
    const lines = [];
    if (src.repo) lines.push(`Repo: ${src.repo}`);
    if (src.branch) lines.push(`Branch: ${src.branch}`);
    if (src.commit) lines.push(`Commit: ${src.commit}${src.dirty ? ' (dirty working tree)' : ''}`);
    if (src.commitDate) lines.push(`Commit date: ${src.commitDate}`);
    if (src.commitTitle) lines.push(`Message: ${src.commitTitle}`);
    if (src.route) lines.push(`Route: ${src.route}`);
    if (src.captureMode) {
      const m = formatModeLabel(src.captureMode);
      lines.push(`Capture: ${m.desc}`);
    }
    if (src.inferredAt) lines.push(`Captured at: ${src.inferredAt}`);
    if (latestCommit && src.commit && src.commit !== latestCommit) {
      lines.push(`⚠ Outdated: project latest is ${shortSha(latestCommit)}`);
    }
    return lines.join('\n');
  }

  function buildProvenanceBadgesHTML(scr, latestCommit) {
    const src = scr.source || null;
    const stale = isScreenStale(scr, latestCommit);
    const parts = [];

    if (src && src.commit) {
      const sha = shortSha(src.commit) + (src.dirty ? '*' : '');
      const url = commitLinkUrl(src);
      const cls = stale ? 'provenance-pill is-stale' : (src.captureMode === 'live-dom' ? 'provenance-pill is-exact' : 'provenance-pill');
      const prefix = stale ? 'stale ' : '';
      const tip = formatSourceTooltip(src, latestCommit);
      if (url) {
        parts.push(
          `<a class="${cls}" href="${escapeHtml(url)}" target="_blank" rel="noopener" title="${escapeHtml(tip)}">${prefix}@${escapeHtml(sha)}</a>`
        );
      } else {
        parts.push(
          `<button type="button" class="${cls} btn-copy-sha" data-sha="${escapeHtml(src.commit)}" title="${escapeHtml(tip)}">${prefix}@${escapeHtml(sha)}</button>`
        );
      }
    } else if (latestCommit) {
      parts.push(
        `<span class="provenance-pill is-stale" title="${escapeHtml(formatSourceTooltip(src, latestCommit))}">untracked</span>`
      );
    }

    if (src && src.captureMode) {
      const m = formatModeLabel(src.captureMode);
      parts.push(
        `<span class="provenance-mode-tag ${m.cls}" title="${escapeHtml(m.desc)}">${escapeHtml(m.label)}</span>`
      );
    }

    return parts.join('');
  }

  function renderProjectSourceMeta() {
    if (!projectSourceMeta) return;
    const cur = getActiveProjectObj();
    if (!cur) {
      projectSourceMeta.hidden = true;
      return;
    }

    const src = cur.source || null;
    const latestCommit = getProjectLatestCommit();
    const staleCount = latestCommit
      ? screens.filter((s) => isScreenStale(s, latestCommit)).length
      : 0;

    if (!src && screens.length === 0) {
      projectSourceMeta.hidden = true;
      return;
    }

    projectSourceMeta.hidden = false;
    const repoLabel = (src && src.repo) || '';
    const commitDate = src && (src.commitDate || src.inferredAt) ? formatShortDate(src.commitDate || src.inferredAt) : '';

    if (src && src.commit) {
      const sha = shortSha(src.commit) + (src.dirty ? '*' : '');
      const url = commitLinkUrl(src);
      const tip = formatSourceTooltip(src, latestCommit);
      const commitBadge = url
        ? `<a class="provenance-pill ${src.captureMode === 'live-dom' ? 'is-exact' : ''}" href="${escapeHtml(url)}" target="_blank" rel="noopener" title="${escapeHtml(tip)}">${src.branch ? escapeHtml(src.branch) + '@' : '@'}${escapeHtml(sha)}</a>`
        : `<button type="button" class="provenance-pill btn-copy-sha ${src.captureMode === 'live-dom' ? 'is-exact' : ''}" data-sha="${escapeHtml(src.commit)}" title="${escapeHtml(tip)}">${src.branch ? escapeHtml(src.branch) + '@' : '@'}${escapeHtml(sha)}</button>`;

      const staleBadge =
        staleCount > 0
          ? `<span class="provenance-pill is-stale" title="${staleCount} screen(s) were not captured at ${escapeHtml(shortSha(latestCommit))}">${staleCount} stale</span>`
          : '';

      projectSourceMeta.innerHTML = `
        ${repoLabel || commitDate ? `<div class="project-source-row"><span class="project-source-repo" title="${escapeHtml(repoLabel)}">${escapeHtml(repoLabel || 'Linked source')}</span>${commitDate ? `<span class="project-source-date">${escapeHtml(commitDate)}</span>` : ''}</div>` : ''}
        <div class="project-source-actions">
          ${commitBadge}
          ${staleBadge}
          <button type="button" class="provenance-reinfer-btn" id="btnSidebarReinfer" title="Generate 1:1 re-capture prompt for this project">Re-infer</button>
        </div>
      `;
    } else {
      projectSourceMeta.innerHTML = `
        <div class="project-source-actions">
          <span class="provenance-pill is-unversioned" title="No git commit provenance recorded on these screens yet">No commit tracked</span>
          <button type="button" class="provenance-reinfer-btn" id="btnSidebarReinfer" title="Infer 1:1 screens with commit tracking">Infer 1:1</button>
        </div>
      `;
    }

    const reinferBtn = projectSourceMeta.querySelector('#btnSidebarReinfer');
    if (reinferBtn) {
      reinferBtn.addEventListener('click', () => openAgentModal('infer'));
    }
    bindCopyShaButtons(projectSourceMeta);
  }

  function bindCopyShaButtons(root) {
    root.querySelectorAll('.btn-copy-sha').forEach((btn) => {
      if (btn.dataset.boundCopy) return;
      btn.dataset.boundCopy = '1';
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const sha = btn.dataset.sha;
        if (!sha) return;
        navigator.clipboard.writeText(sha).then(() => {
          showToast({ title: 'Copied commit SHA', body: `<code>${escapeHtml(sha)}</code>` });
        });
      });
    });
  }

  function updateUrlProject() {
    const url = new URL(window.location);
    url.searchParams.set('project', currentProject);
    if (currentOrg && currentOrg !== 'all') {
      url.searchParams.set('org', currentOrg);
    } else {
      url.searchParams.delete('org');
    }
    window.history.replaceState({}, '', url);
    if (inferTargetProject) {
      inferTargetProject.value = currentProject;
      updateInferPrompt();
    }
  }

  if (orgSelect) {
    orgSelect.addEventListener('change', () => setOrgFilter(orgSelect.value));
  }

  projectSelect.addEventListener('change', () => {
    currentProject = projectSelect.value;
    selectedScreen = null;
    updateActiveProjectBreadcrumb();
    updateUrlProject();
    loadScreens(true);
    if (isMobileDrawerMode()) {
      toggleSidebar(false);
    }
  });

  // =========================================================================
  // 2. Pan, Zoom, Fit & Focus Screen
  // =========================================================================
  function updateTransform() {
    if (isMobileStackMode()) return;
    world.style.transform = `translate(${panX}px, ${panY}px) scale(${scale})`;
    if (zoomLabel) {
      zoomLabel.textContent = `${Math.round(scale * 100)}%`;
    }
  }

  function fitCanvas() {
    if (isMobileStackMode()) return;
    const cards = Array.from(world.querySelectorAll('.screen-card'));
    if (cards.length === 0) {
      scale = 1;
      panX = 0;
      panY = 0;
      updateTransform();
      return;
    }

    const vpRect = viewport.getBoundingClientRect();
    const firstCard = cards[0];
    const cardWidth = firstCard.offsetWidth || 1280;
    const cardHeight = firstCard.offsetHeight || 766;

    // Fit the first screen comfortably with breathing room, or all screens if <= 2 fit nicely
    let targetW = cardWidth;
    if (cards.length === 2) {
      targetW = cards.reduce((acc, c) => acc + (c.offsetWidth || 1280), 0) + 40;
    }

    const padX = 88;
    const padTop = 44;
    const padBottom = 88;
    const availW = Math.max(320, vpRect.width - padX);
    const availH = Math.max(280, vpRect.height - padTop - padBottom);

    let fitScale = Math.min(availW / targetW, availH / cardHeight, 1);
    if (cards.length === 2 && fitScale < 0.42) {
      // If 2 cards together are too tiny, fit the first card crisply instead
      targetW = cardWidth;
      fitScale = Math.min(availW / targetW, availH / cardHeight, 1);
    }

    scale = Math.max(0.25, Math.min(1, fitScale));
    const renderedW = targetW * scale;
    const renderedH = cardHeight * scale;
    const worldPadX = 56;
    const worldPadY = 48;

    panX = Math.max(24, (vpRect.width - renderedW) / 2) - worldPadX * scale;
    panY = Math.max(20, (vpRect.height - padBottom - renderedH) / 2 + 12) - worldPadY * scale;
    updateTransform();
  }

  function focusScreen(name) {
    selectedScreen = name;
    renderScreenNavList();
    document.querySelectorAll('.screen-card').forEach((c) => {
      c.classList.toggle('selected', c.dataset.name === name);
    });

    const card = world.querySelector(`.screen-card[data-name="${CSS.escape(name)}"]`);
    if (!card) return;

    if (isMobileStackMode()) {
      card.scrollIntoView({ behavior: 'smooth', block: 'start' });
      toggleSidebar(false);
      return;
    }

    const vpRect = viewport.getBoundingClientRect();
    const cardW = card.offsetWidth || 1280;
    const cardH = card.offsetHeight || 766;
    const availW = Math.max(320, vpRect.width - 88);
    const availH = Math.max(280, vpRect.height - 132);
    scale = Math.max(0.25, Math.min(1, Math.min(availW / cardW, availH / cardH)));

    panX = (vpRect.width - cardW * scale) / 2 - card.offsetLeft * scale;
    panY = Math.max(20, (vpRect.height - 76 - cardH * scale) / 2) - card.offsetTop * scale;
    updateTransform();
  }

  viewport.addEventListener('mousedown', (e) => {
    if (isMobileStackMode()) return;
    if (e.target === viewport || e.target === world) {
      isPanning = true;
      viewport.classList.add('panning');
      startX = e.clientX - panX;
      startY = e.clientY - panY;
    }
  });

  window.addEventListener('mousemove', (e) => {
    if (!isPanning) return;
    panX = e.clientX - startX;
    panY = e.clientY - startY;
    updateTransform();
  });

  window.addEventListener('mouseup', () => {
    if (!isPanning) return;
    isPanning = false;
    viewport.classList.remove('panning');
  });

  viewport.addEventListener(
    'wheel',
    (e) => {
      if (isMobileStackMode()) return;
      e.preventDefault();
      const zoomFactor = e.deltaY < 0 ? 1.08 : 0.92;
      const newScale = Math.min(Math.max(scale * zoomFactor, 0.25), 2.5);

      const rect = viewport.getBoundingClientRect();
      const mouseX = e.clientX - rect.left;
      const mouseY = e.clientY - rect.top;

      panX = mouseX - (mouseX - panX) * (newScale / scale);
      panY = mouseY - (mouseY - panY) * (newScale / scale);
      scale = newScale;

      updateTransform();
    },
    { passive: false }
  );

  btnZoomIn.addEventListener('click', () => {
    scale = Math.min(scale * 1.18, 2.5);
    updateTransform();
  });

  btnZoomOut.addEventListener('click', () => {
    scale = Math.max(scale / 1.18, 0.25);
    updateTransform();
  });

  btnFitCanvas.addEventListener('click', fitCanvas);

  btnResetZoom.addEventListener('click', () => {
    scale = 1;
    panX = 24;
    panY = 16;
    updateTransform();
  });

  // =========================================================================
  // 3. Mode Switching (Inspect / Interact)
  // =========================================================================
  function setMode(mode) {
    currentMode = mode;
    const isInspect = mode === 'inspect';

    [btnInspectMode, btnInspectModeMobile].forEach((btn) => {
      if (!btn) return;
      btn.classList.toggle('active', isInspect);
      btn.setAttribute('aria-pressed', String(isInspect));
    });
    [btnInteractiveMode, btnInteractiveModeMobile].forEach((btn) => {
      if (!btn) return;
      btn.classList.toggle('active', !isInspect);
      btn.setAttribute('aria-pressed', String(!isInspect));
    });

    document.querySelectorAll('.screen-iframe').forEach((iframe) => {
      try {
        iframe.contentWindow.postMessage(
          { type: 'SET_INSPECT_MODE', enabled: isInspect },
          '*'
        );
      } catch (e) {}
    });
  }

  btnInspectMode.addEventListener('click', () => setMode('inspect'));
  btnInteractiveMode.addEventListener('click', () => setMode('interactive'));
  if (btnInspectModeMobile) btnInspectModeMobile.addEventListener('click', () => setMode('inspect'));
  if (btnInteractiveModeMobile) btnInteractiveModeMobile.addEventListener('click', () => setMode('interactive'));

  // =========================================================================
  // 4. Screens Loading, Sidebar Navigator & Card Rendering
  // =========================================================================
  async function loadScreens(autoFit = false) {
    try {
      const res = await fetch(`/api/projects/${encodeURIComponent(currentProject)}/screens`);
      screens = (await res.json()) || [];
      screens.sort((a, b) => a.name.localeCompare(b.name));
      renderScreens();
      if (autoFit) {
        requestAnimationFrame(fitCanvas);
      }
    } catch (err) {
      console.error('Failed to load screens:', err);
    }
  }

  function renderScreenNavList() {
    if (!screenNavList) return;
    screenNavList.innerHTML = '';

    if (sidebarScreenCount) {
      sidebarScreenCount.textContent = String(screens.length);
    }

    if (screens.length === 0) {
      const li = document.createElement('li');
      li.className = 'screen-nav-empty';
      li.textContent = 'No screens in this project';
      screenNavList.appendChild(li);
      return;
    }

    const latestCommit = getProjectLatestCommit();
    screens.forEach((scr) => {
      const li = document.createElement('li');
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'screen-nav-item' + (selectedScreen === scr.name ? ' active' : '');
      const stale = isScreenStale(scr, latestCommit);
      const sha = scr.source && scr.source.commit ? shortSha(scr.source.commit) + (scr.source.dirty ? '*' : '') : '';
      const reactionBadge = buildReactionNavBadge(scr.feedback);
      btn.title = `${scr.title || scr.name} (${scr.name})\n${formatSourceTooltip(scr.source, latestCommit)}`;
      btn.innerHTML = `
        <span class="screen-nav-title-row">
          <span class="screen-nav-title">${escapeHtml(scr.title || scr.name)}</span>
          ${reactionBadge}
        </span>
        <span class="screen-nav-meta">
          <span class="screen-nav-file">${escapeHtml(scr.name)}</span>
          ${sha ? `<span class="screen-nav-sha${stale ? ' is-stale' : ''}">@${escapeHtml(sha)}</span>` : (latestCommit ? '<span class="screen-nav-sha is-stale">untracked</span>' : '')}
        </span>
      `;
      btn.addEventListener('click', () => focusScreen(scr.name));
      li.appendChild(btn);
      screenNavList.appendChild(li);
    });
  }

  function buildReactionNavBadge(fb) {
    if (!fb || (!fb.reaction && !fb.note)) return '';
    if (fb.reaction === 'favorite') {
      return '<span class="nav-reaction is-favorite" title="Favorited">★</span>';
    }
    if (fb.reaction === 'like') {
      return '<span class="nav-reaction is-like" title="Liked">👍</span>';
    }
    if (fb.reaction === 'reject') {
      return '<span class="nav-reaction is-reject" title="Rejected">✕</span>';
    }
    return '<span class="nav-reaction is-note" title="Has note">✎</span>';
  }

  function syncCardFeedbackUI(card, fb) {
    if (!card) return;
    const reaction = (fb && fb.reaction) || '';
    const note = (fb && fb.note) || '';
    card.dataset.reaction = reaction;
    card.querySelectorAll('.btn-react').forEach((btn) => {
      const active = btn.dataset.reaction === reaction;
      btn.classList.toggle('active', active);
      btn.setAttribute('aria-pressed', String(active));
    });
    const noteInput = card.querySelector('.card-note-input');
    if (noteInput && document.activeElement !== noteInput) {
      noteInput.value = note;
    }
  }

  async function saveScreenFeedback(screenName, reaction, note, statusEl) {
    try {
      if (statusEl) {
        statusEl.textContent = 'Saving…';
        statusEl.classList.add('visible');
      }
      const res = await fetch(
        `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(screenName)}/feedback`,
        {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ reaction: reaction || '', note: note || '' }),
        }
      );
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const saved = await res.json();
      const scr = screens.find((s) => s.name === screenName);
      if (scr) {
        scr.feedback = saved.reaction || saved.note ? saved : null;
      }
      const card = world.querySelector(`.screen-card[data-name="${CSS.escape(screenName)}"]`);
      syncCardFeedbackUI(card, scr ? scr.feedback : null);
      renderScreenNavList();
      if (statusEl) {
        statusEl.textContent = 'Saved';
        clearTimeout(statusEl._hideTimer);
        statusEl._hideTimer = setTimeout(() => {
          statusEl.classList.remove('visible');
        }, 1400);
      }
    } catch (err) {
      if (statusEl) statusEl.classList.remove('visible');
      showToast({ title: 'Feedback failed', body: escapeHtml(err.message) });
    }
  }

  function renderScreens() {
    const existingCards = new Map();
    world.querySelectorAll('.screen-card').forEach((card) => {
      existingCards.set(card.dataset.name, card);
    });

    emptyState.hidden = screens.length > 0;
    screenCountLabel.textContent = `${screens.length} screen${screens.length === 1 ? '' : 's'}`;
    const latestCommit = getProjectLatestCommit();

    screens.forEach((scr) => {
      if (existingCards.has(scr.name)) {
        const card = existingCards.get(scr.name);
        const titleEl = card.querySelector('.screen-title-text');
        if (titleEl) {
          titleEl.textContent = scr.title || scr.name;
          titleEl.title = scr.title || scr.name;
        }
        const provEl = card.querySelector('.card-provenance-slot');
        if (provEl) {
          provEl.innerHTML = buildProvenanceBadgesHTML(scr, latestCommit);
          bindCopyShaButtons(provEl);
        }
        const histCountEl = card.querySelector('.history-btn-count');
        if (histCountEl) {
          histCountEl.textContent = scr.snapshotCount > 0 ? String(scr.snapshotCount) : '';
        }
        syncCardFeedbackUI(card, scr.feedback);
        existingCards.delete(scr.name);
      } else {
        const card = createScreenCard(scr, latestCommit);
        world.appendChild(card);
      }
    });

    existingCards.forEach((card) => card.remove());
    renderScreenNavList();
    renderProjectSourceMeta();
  }

  function createScreenCard(scr, latestCommit) {
    const card = document.createElement('article');
    card.className = 'screen-card';
    card.dataset.name = scr.name;
    card.style.inlineSize = '1280px';

    const renderUrl = `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(scr.name)}/render`;
    const displayTitle = scr.title || scr.name;
    const provenanceHtml = buildProvenanceBadgesHTML(scr, latestCommit ?? getProjectLatestCommit());

    card.innerHTML = `
      <header class="card-header">
        <div class="card-title-bar">
          <span class="screen-title-text" title="${escapeHtml(displayTitle)}">${escapeHtml(displayTitle)}</span>
          <span class="screen-name-tag" title="${escapeHtml(scr.name)}">${escapeHtml(scr.name)}</span>
          <span class="card-provenance-slot">${provenanceHtml}</span>
        </div>
        <div class="card-controls">
          <div class="card-viewport-presets" role="group" aria-label="Viewport preset">
            <button type="button" class="btn-preset active" data-width="1280px" title="Desktop (1280px)">Desktop</button>
            <button type="button" class="btn-preset" data-width="768px" title="Tablet (768px)">Tablet</button>
            <button type="button" class="btn-preset" data-width="390px" title="Mobile (390px)">Mobile</button>
          </div>
          <div class="card-actions">
            <button type="button" class="icon-btn icon-btn-sm btn-history-screen" aria-label="View snapshots and history" title="Snapshots & history">
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"></circle><polyline points="12 7 12 12 15 15"></polyline></svg>
              <span class="history-btn-count">${scr.snapshotCount > 0 ? escapeHtml(String(scr.snapshotCount)) : ''}</span>
            </button>
            <button type="button" class="icon-btn icon-btn-sm btn-open-tab" aria-label="Open screen in new tab" title="Open in new tab">
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"></path><polyline points="15 3 21 3 21 9"></polyline><line x1="10" y1="14" x2="21" y2="3"></line></svg>
            </button>
            <button type="button" class="icon-btn icon-btn-sm danger btn-delete-screen" aria-label="Delete screen" title="Delete screen">
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path></svg>
            </button>
          </div>
        </div>
      </header>
      <div class="card-progress"></div>
      <div class="card-body">
        <iframe class="screen-iframe" src="${renderUrl}" title="${escapeHtml(displayTitle)}" sandbox="allow-scripts allow-same-origin allow-modals"></iframe>
      </div>
      <footer class="card-feedback-bar" aria-label="Visual feedback for AI">
        <div class="card-reactions" role="group" aria-label="Reaction">
          <button type="button" class="btn-react btn-react-favorite" data-reaction="favorite" aria-pressed="false" title="Favorite — pick this direction">
            <span aria-hidden="true">★</span>
            <span class="react-label">Favorite</span>
          </button>
          <button type="button" class="btn-react btn-react-like" data-reaction="like" aria-pressed="false" title="Like — parts of this work well">
            <span aria-hidden="true">👍</span>
            <span class="react-label">Like</span>
          </button>
          <button type="button" class="btn-react btn-react-reject" data-reaction="reject" aria-pressed="false" title="Reject — avoid this style">
            <span aria-hidden="true">✕</span>
            <span class="react-label">Reject</span>
          </button>
        </div>
        <div class="card-note-wrap">
          <input
            type="text"
            class="card-note-input"
            placeholder="Note for AI (e.g. love palette, motion too slow)…"
            aria-label="Feedback note for ${escapeHtml(displayTitle)}"
            maxlength="2000"
          />
          <span class="card-note-status" aria-live="polite"></span>
        </div>
      </footer>
    `;
    bindCopyShaButtons(card);
    syncCardFeedbackUI(card, scr.feedback);

    const noteInput = card.querySelector('.card-note-input');
    const noteStatus = card.querySelector('.card-note-status');

    card.querySelectorAll('.btn-react').forEach((btn) => {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const curReaction = card.dataset.reaction || '';
        const nextReaction = curReaction === btn.dataset.reaction ? '' : btn.dataset.reaction;
        saveScreenFeedback(scr.name, nextReaction, noteInput ? noteInput.value : '', noteStatus);
      });
    });

    if (noteInput) {
      let lastSavedNote = (scr.feedback && scr.feedback.note) || '';
      const commitNote = () => {
        const trimmed = noteInput.value.trim();
        if (trimmed === lastSavedNote) return;
        lastSavedNote = trimmed;
        saveScreenFeedback(scr.name, card.dataset.reaction || '', trimmed, noteStatus);
      };
      noteInput.addEventListener('pointerdown', (e) => e.stopPropagation());
      noteInput.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') {
          e.preventDefault();
          commitNote();
          noteInput.blur();
        }
      });
      noteInput.addEventListener('blur', commitNote);
    }

    const presets = card.querySelectorAll('.btn-preset');
    presets.forEach((btn) => {
      btn.addEventListener('click', () => {
        presets.forEach((b) => b.classList.remove('active'));
        btn.classList.add('active');
        card.style.inlineSize = btn.dataset.width;
      });
    });

    card.querySelector('.btn-history-screen').addEventListener('click', () => {
      openHistoryModal(scr.name);
    });

    card.querySelector('.btn-open-tab').addEventListener('click', () => {
      window.open(renderUrl, '_blank', 'noopener');
    });

    card.querySelector('.btn-delete-screen').addEventListener('click', () => {
      pendingDeleteScreen = scr.name;
      deleteScreenName.textContent = scr.name;
      deleteScreenProject.textContent = currentProject;
      openModal(deleteScreenModal, btnConfirmDeleteScreen);
    });

    const iframe = card.querySelector('.screen-iframe');
    iframe.addEventListener('load', () => {
      try {
        iframe.contentWindow.postMessage(
          { type: 'SET_INSPECT_MODE', enabled: currentMode === 'inspect' },
          '*'
        );
      } catch (e) {}
    });

    return card;
  }

  // Delete Screen Confirmation Modal
  btnCloseDeleteScreenModal.addEventListener('click', () => closeModal(deleteScreenModal));
  btnCancelDeleteScreen.addEventListener('click', () => closeModal(deleteScreenModal));
  btnConfirmDeleteScreen.addEventListener('click', async () => {
    if (!pendingDeleteScreen) return;
    const nameToDelete = pendingDeleteScreen;
    pendingDeleteScreen = null;
    closeModal(deleteScreenModal);
    try {
      const res = await fetch(
        `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(nameToDelete)}`,
        { method: 'DELETE' }
      );
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
    } catch (err) {
      showToast({ title: 'Delete Failed', body: err.message });
    }
  });

  // =========================================================================
  // 4b. Screen History & Snapshots Modal (Preview, Compare, HTML Diff, Restore)
  // =========================================================================
  function formatSnapshotTime(iso) {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    return d.toLocaleString(undefined, {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  }

  function formatBytes(n) {
    if (!n || n < 1024) return `${n || 0} B`;
    return `${(n / 1024).toFixed(1)} KB`;
  }

  function setHistoryView(mode) {
    currentHistoryView = mode;
    if (historyViewMode) {
      historyViewMode.querySelectorAll('[data-hmode]').forEach((btn) => {
        const active = btn.dataset.hmode === mode;
        btn.classList.toggle('active', active);
        btn.setAttribute('aria-pressed', String(active));
      });
    }
    renderHistoryStage();
  }

  if (historyViewMode) {
    historyViewMode.querySelectorAll('[data-hmode]').forEach((btn) => {
      btn.addEventListener('click', () => setHistoryView(btn.dataset.hmode));
    });
  }

  if (btnCloseHistoryModal) {
    btnCloseHistoryModal.addEventListener('click', () => {
      historyTargetScreen = null;
      closeModal(historyModal);
    });
  }

  async function openHistoryModal(screenName) {
    historyTargetScreen = screenName;
    selectedSnapshotId = null;
    if (historyScreenName) historyScreenName.textContent = screenName;
    if (inputSnapshotLabel) inputSnapshotLabel.value = '';
    openModal(historyModal, inputSnapshotLabel);
    await loadSnapshotsForModal();
  }

  async function loadSnapshotsForModal() {
    if (!historyTargetScreen) return;
    try {
      const res = await fetch(
        `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(historyTargetScreen)}/snapshots`
      );
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      historySnapshots = (await res.json()) || [];
      if (historyCountBadge) historyCountBadge.textContent = String(historySnapshots.length);

      // Update in-memory card badge count
      const scr = screens.find((s) => s.name === historyTargetScreen);
      if (scr) {
        scr.snapshotCount = historySnapshots.length;
        const card = world.querySelector(`.screen-card[data-name="${CSS.escape(historyTargetScreen)}"]`);
        const countEl = card && card.querySelector('.history-btn-count');
        if (countEl) countEl.textContent = historySnapshots.length > 0 ? String(historySnapshots.length) : '';
      }

      if (!selectedSnapshotId || !historySnapshots.some((s) => s.id === selectedSnapshotId)) {
        selectedSnapshotId = historySnapshots.length > 0 ? historySnapshots[0].id : null;
      }
      renderHistoryList();
      await renderHistoryStage();
    } catch (err) {
      showToast({ title: 'Failed to load history', body: escapeHtml(err.message) });
    }
  }

  function renderHistoryList() {
    if (!historyList) return;
    historyList.innerHTML = '';

    if (historySnapshots.length === 0) {
      const li = document.createElement('li');
      li.className = 'screen-nav-empty';
      li.textContent = 'No revisions saved yet';
      historyList.appendChild(li);
      return;
    }

    historySnapshots.forEach((snap) => {
      const li = document.createElement('li');
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'history-item-btn' + (snap.id === selectedSnapshotId ? ' active' : '');
      const label = snap.label || (snap.auto ? 'Auto revision' : 'Snapshot');
      const kindText = snap.auto ? 'auto' : 'pinned';
      const sha = snap.source && snap.source.commit ? `@${shortSha(snap.source.commit)}` : '';
      btn.innerHTML = `
        <span class="history-item-top">
          <span class="history-item-label" title="${escapeHtml(label)}">${escapeHtml(label)}</span>
          <span class="history-item-kind${snap.auto ? '' : ' is-manual'}">${kindText}</span>
        </span>
        <span class="history-item-meta">
          <span>${escapeHtml(formatSnapshotTime(snap.createdAt))}</span>
          <span>${escapeHtml(sha ? `${sha} · ${formatBytes(snap.sizeBytes)}` : formatBytes(snap.sizeBytes))}</span>
        </span>
      `;
      btn.addEventListener('click', () => {
        selectedSnapshotId = snap.id;
        renderHistoryList();
        renderHistoryStage();
      });
      li.appendChild(btn);
      historyList.appendChild(li);
    });
  }

  function computeLineDiff(oldText, newText) {
    const a = String(oldText || '').split('\n');
    const b = String(newText || '').split('\n');
    const maxCells = 400000;
    if (a.length * b.length > maxCells) {
      // Fallback linear comparison for very large HTML snapshots
      const ops = [];
      const maxLen = Math.max(a.length, b.length);
      for (let i = 0; i < maxLen; i++) {
        if (i < a.length && i < b.length && a[i] === b[i]) {
          ops.push({ type: 'eq', line: a[i] });
        } else {
          if (i < a.length) ops.push({ type: 'del', line: a[i] });
          if (i < b.length) ops.push({ type: 'add', line: b[i] });
        }
      }
      return ops;
    }

    // Standard LCS DP for clean minimal line diffs
    const n = a.length;
    const m = b.length;
    const dp = Array.from({ length: n + 1 }, () => new Uint32Array(m + 1));
    for (let i = n - 1; i >= 0; i--) {
      for (let j = m - 1; j >= 0; j--) {
        if (a[i] === b[j]) dp[i][j] = dp[i + 1][j + 1] + 1;
        else dp[i][j] = dp[i + 1][j] >= dp[i][j + 1] ? dp[i + 1][j] : dp[i][j + 1];
      }
    }

    const ops = [];
    let i = 0;
    let j = 0;
    while (i < n && j < m) {
      if (a[i] === b[j]) {
        ops.push({ type: 'eq', line: a[i] });
        i++;
        j++;
      } else if (dp[i + 1][j] >= dp[i][j + 1]) {
        ops.push({ type: 'del', line: a[i] });
        i++;
      } else {
        ops.push({ type: 'add', line: b[j] });
        j++;
      }
    }
    while (i < n) ops.push({ type: 'del', line: a[i++] });
    while (j < m) ops.push({ type: 'add', line: b[j++] });
    return ops;
  }

  async function renderHistoryStage() {
    const snap = historySnapshots.find((s) => s.id === selectedSnapshotId) || null;
    const hasSnap = Boolean(snap && historyTargetScreen);

    if (btnRestoreSnapshot) btnRestoreSnapshot.disabled = !hasSnap;
    if (btnDeleteSnapshot) btnDeleteSnapshot.disabled = !hasSnap;
    if (historyEmpty) historyEmpty.hidden = hasSnap;

    if (!hasSnap) {
      if (historyStageMeta) historyStageMeta.textContent = '';
      if (historyPreviewIframe) historyPreviewIframe.hidden = true;
      if (historyComparePane) historyComparePane.hidden = true;
      if (historyDiffPane) historyDiffPane.hidden = true;
      return;
    }

    const snapRenderUrl = `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(historyTargetScreen)}/snapshots/${encodeURIComponent(snap.id)}/render`;
    const liveRenderUrl = `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(historyTargetScreen)}/render?t=${Date.now()}`;
    const label = snap.label || (snap.auto ? 'Auto revision' : 'Snapshot');
    const sha = snap.source && snap.source.commit ? ` · @${shortSha(snap.source.commit)}` : '';
    if (historyStageMeta) {
      historyStageMeta.textContent = `${label} · ${formatSnapshotTime(snap.createdAt)}${sha}`;
      historyStageMeta.title = historyStageMeta.textContent;
    }

    if (historyPreviewIframe) historyPreviewIframe.hidden = currentHistoryView !== 'preview';
    if (historyComparePane) historyComparePane.hidden = currentHistoryView !== 'compare';
    if (historyDiffPane) historyDiffPane.hidden = currentHistoryView !== 'diff';

    if (currentHistoryView === 'preview') {
      if (historyPreviewIframe && historyPreviewIframe.src !== window.location.origin + snapRenderUrl) {
        historyPreviewIframe.src = snapRenderUrl;
      }
    } else if (currentHistoryView === 'compare') {
      if (historyCompareLeftLabel) {
        historyCompareLeftLabel.textContent = `Snapshot: ${label} (${formatSnapshotTime(snap.createdAt)})`;
      }
      if (historyCompareLeft) historyCompareLeft.src = snapRenderUrl;
      if (historyCompareRight) historyCompareRight.src = liveRenderUrl;
    } else if (currentHistoryView === 'diff') {
      if (historyDiffSummary) historyDiffSummary.textContent = 'Computing HTML diff…';
      if (historyDiffCode) historyDiffCode.innerHTML = '';
      try {
        const snapRes = await fetch(
          `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(historyTargetScreen)}/snapshots/${encodeURIComponent(snap.id)}`
        );
        if (!snapRes.ok) throw new Error(`HTTP ${snapRes.status}`);
        const fullSnap = await snapRes.json();
        const liveScr = screens.find((s) => s.name === historyTargetScreen);
        const liveHtml = liveScr ? liveScr.html : '';

        const ops = computeLineDiff(fullSnap.html || '', liveHtml || '');
        let adds = 0;
        let dels = 0;
        const changedIdx = new Set();
        ops.forEach((op, idx) => {
          if (op.type === 'add') {
            adds++;
            for (let k = Math.max(0, idx - 3); k <= Math.min(ops.length - 1, idx + 3); k++) changedIdx.add(k);
          } else if (op.type === 'del') {
            dels++;
            for (let k = Math.max(0, idx - 3); k <= Math.min(ops.length - 1, idx + 3); k++) changedIdx.add(k);
          }
        });

        if (historyDiffSummary) {
          historyDiffSummary.textContent =
            adds === 0 && dels === 0
              ? 'Snapshot matches the current live screen (0 line changes).'
              : `Comparing snapshot → current live screen: +${adds} added, -${dels} removed`;
        }

        if (historyDiffCode) {
          if (adds === 0 && dels === 0) {
            historyDiffCode.innerHTML = `<span class="diff-line diff-ctx">No HTML differences between this snapshot and the current screen.</span>`;
          } else {
            const chunks = [];
            let prevShown = -1;
            ops.forEach((op, idx) => {
              if (!changedIdx.has(idx)) return;
              if (prevShown !== -1 && idx > prevShown + 1) {
                chunks.push(`<span class="diff-line diff-sep">@@ … ${idx - prevShown - 1} unchanged lines … @@</span>`);
              }
              const prefix = op.type === 'add' ? '+ ' : op.type === 'del' ? '- ' : '  ';
              const cls = op.type === 'add' ? 'diff-add' : op.type === 'del' ? 'diff-del' : 'diff-ctx';
              chunks.push(`<span class="diff-line ${cls}">${prefix}${escapeHtml(op.line)}</span>`);
              prevShown = idx;
            });
            historyDiffCode.innerHTML = chunks.join('');
          }
        }
      } catch (err) {
        if (historyDiffSummary) historyDiffSummary.textContent = `Diff failed: ${err.message}`;
      }
    }
  }

  if (createSnapshotForm) {
    createSnapshotForm.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (!historyTargetScreen) return;
      const label = inputSnapshotLabel ? inputSnapshotLabel.value.trim() : '';
      try {
        const res = await fetch(
          `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(historyTargetScreen)}/snapshots`,
          {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ label }),
          }
        );
        if (!res.ok) throw new Error(await res.text());
        const created = await res.json();
        if (inputSnapshotLabel) inputSnapshotLabel.value = '';
        selectedSnapshotId = created.id;
        await loadSnapshotsForModal();
        showToast({ title: 'Snapshot saved', body: escapeHtml(created.label || created.id) });
      } catch (err) {
        showToast({ title: 'Snapshot failed', body: escapeHtml(err.message) });
      }
    });
  }

  if (btnRestoreSnapshot) {
    btnRestoreSnapshot.addEventListener('click', async () => {
      if (!historyTargetScreen || !selectedSnapshotId) return;
      try {
        const res = await fetch(
          `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(historyTargetScreen)}/snapshots/${encodeURIComponent(selectedSnapshotId)}/restore`,
          { method: 'POST' }
        );
        if (!res.ok) throw new Error(await res.text());
        await loadScreens(false);
        await loadSnapshotsForModal();
        showToast({ title: 'Snapshot restored', body: `"${escapeHtml(historyTargetScreen)}" rolled back cleanly.` });
      } catch (err) {
        showToast({ title: 'Restore failed', body: escapeHtml(err.message) });
      }
    });
  }

  if (btnDeleteSnapshot) {
    btnDeleteSnapshot.addEventListener('click', async () => {
      if (!historyTargetScreen || !selectedSnapshotId) return;
      try {
        const res = await fetch(
          `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(historyTargetScreen)}/snapshots/${encodeURIComponent(selectedSnapshotId)}`,
          { method: 'DELETE' }
        );
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        selectedSnapshotId = null;
        await loadSnapshotsForModal();
        showToast({ title: 'Snapshot deleted', body: 'Removed revision from history.' });
      } catch (err) {
        showToast({ title: 'Delete failed', body: escapeHtml(err.message) });
      }
    });
  }

  // =========================================================================
  // 5. Element Inspector Listener
  // =========================================================================
  window.addEventListener('message', (event) => {
    if (event.data && event.data.type === 'DESIGNOBO_ELEMENT_PICKED') {
      const { reference, tag, selector, text } = event.data;

      navigator.clipboard.writeText(reference).then(
        () => {
          showToast({
            title: 'Copied element reference',
            body: `<strong>&lt;${escapeHtml(tag)}&gt;</strong> ${escapeHtml(text || selector)}`,
            snippet: reference,
          });
        },
        () => {
          showToast({
            title: 'Element selected',
            body: escapeHtml(reference),
          });
        }
      );
    }
  });

  // =========================================================================
  // 6. Toast Notifications
  // =========================================================================
  function showToast({ title, body, snippet }) {
    const toast = document.createElement('div');
    toast.className = 'toast';
    toast.innerHTML = `
      <div class="toast-icon" aria-hidden="true">✓</div>
      <div class="toast-content">
        <div class="toast-title">${escapeHtml(title)}</div>
        ${body ? `<div class="toast-body">${body}</div>` : ''}
        ${snippet ? `<div class="toast-snippet">${escapeHtml(snippet)}</div>` : ''}
      </div>
    `;

    toastContainer.appendChild(toast);
    setTimeout(() => {
      toast.style.opacity = '0';
      toast.style.transform = 'translateY(8px)';
      toast.style.transition = 'opacity 180ms cubic-bezier(0.23, 1, 0.32, 1), transform 180ms cubic-bezier(0.23, 1, 0.32, 1)';
      setTimeout(() => toast.remove(), 200);
    }, 4200);
  }

  // =========================================================================
  // 7. SSE Real-Time Sync
  // =========================================================================
  function connectSSE() {
    const eventSource = new EventSource('/events');

    eventSource.onopen = () => {
      sseDot.classList.remove('disconnected');
      sseLabel.textContent = 'Live sync';
      if (sseStatus) sseStatus.setAttribute('aria-label', 'Live sync connected');
    };

    eventSource.onerror = () => {
      sseDot.classList.add('disconnected');
      sseLabel.textContent = 'Reconnecting…';
      if (sseStatus) sseStatus.setAttribute('aria-label', 'Live sync reconnecting');
    };

    eventSource.addEventListener('screen:updated', (e) => {
      try {
        const screen = JSON.parse(e.data);
        if (screen.projectId === currentProject) {
          handleScreenUpdated(screen);
        }
      } catch (err) {
        console.error('Failed to parse screen update:', err);
      }
    });

    eventSource.addEventListener('screen:deleted', (e) => {
      try {
        const { project, name } = JSON.parse(e.data);
        if (project === currentProject) {
          screens = screens.filter((s) => s.name !== name);
          if (selectedScreen === name) selectedScreen = null;
          renderScreens();
          showToast({ title: 'Screen removed', body: `${escapeHtml(name)} was deleted.` });
        }
      } catch (err) {}
    });

    eventSource.addEventListener('project:created', () => loadProjects(false));
    eventSource.addEventListener('project:updated', () => loadProjects(false));

    eventSource.addEventListener('snapshot:created', (e) => {
      try {
        const snap = JSON.parse(e.data);
        if (snap.projectId === currentProject && historyTargetScreen === snap.screenName && historyModal.classList.contains('open')) {
          loadSnapshotsForModal();
        }
      } catch (err) {}
    });

    eventSource.addEventListener('snapshot:deleted', (e) => {
      try {
        const data = JSON.parse(e.data);
        if (data.project === currentProject && historyTargetScreen === data.name && historyModal.classList.contains('open')) {
          loadSnapshotsForModal();
        }
      } catch (err) {}
    });

    eventSource.addEventListener('feedback:updated', (e) => {
      try {
        const fb = JSON.parse(e.data);
        if (fb.projectId === currentProject && fb.screen) {
          const scr = screens.find((s) => s.name === fb.screen);
          if (scr) {
            scr.feedback = fb.reaction || fb.note ? fb : null;
          }
          const card = world.querySelector(`.screen-card[data-name="${CSS.escape(fb.screen)}"]`);
          syncCardFeedbackUI(card, scr ? scr.feedback : null);
          renderScreenNavList();
        }
      } catch (err) {}
    });

    eventSource.addEventListener('feedback:cleared', (e) => {
      try {
        const data = JSON.parse(e.data);
        if (data.project === currentProject) {
          screens.forEach((s) => {
            if (!data.screen || s.name === data.screen) {
              s.feedback = null;
              const card = world.querySelector(`.screen-card[data-name="${CSS.escape(s.name)}"]`);
              syncCardFeedbackUI(card, null);
            }
          });
          renderScreenNavList();
        }
      } catch (err) {}
    });

    eventSource.addEventListener('agent:activity', (e) => {
      try {
        const data = JSON.parse(e.data);
        if (data.active) {
          agentActivity.classList.add('active');
          agentMessage.textContent = data.message || 'Agent updating…';
          if (data.project === currentProject && data.screen) {
            const card = world.querySelector(`.screen-card[data-name="${CSS.escape(data.screen)}"]`);
            if (card) card.classList.add('updating');
          }
        } else {
          agentActivity.classList.remove('active');
          world.querySelectorAll('.screen-card.updating').forEach((c) => c.classList.remove('updating'));
        }
      } catch (err) {}
    });
  }

  function handleScreenUpdated(screen) {
    const idx = screens.findIndex((s) => s.name === screen.name);
    if (idx >= 0) {
      screens[idx] = screen;
    } else {
      screens.push(screen);
      screens.sort((a, b) => a.name.localeCompare(b.name));
    }

    renderScreens();

    const card = world.querySelector(`.screen-card[data-name="${CSS.escape(screen.name)}"]`);
    if (card) {
      card.classList.add('updating');
      const iframe = card.querySelector('.screen-iframe');
      if (iframe) {
        iframe.src = `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(screen.name)}/render?t=${Date.now()}`;
      }
      setTimeout(() => card.classList.remove('updating'), 1000);
    }

    showToast({
      title: 'Screen updated',
      body: `"${escapeHtml(screen.name)}" refreshed live.`,
    });
  }

  // =========================================================================
  // 8. Unified Agent & MCP Modal (Connect + Infer Prompt)
  // =========================================================================
  function updateConnectSnippets() {
    const origin = window.location.origin;
    const isRemote = !/^https?:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/i.test(origin);
    const mcpUrl = `${origin}/mcp/sse`;
    const activeProj = currentProject || 'vinyl-sundays';

    const claudeEl = document.getElementById('claudeSnippet');
    if (claudeEl) {
      claudeEl.textContent = isRemote
        ? `claude mcp add --transport sse designobo ${mcpUrl} --header "Authorization: Bearer $DESIGNOBO_API_TOKEN"`
        : `claude mcp add --transport sse designobo ${mcpUrl}`;
    }

    const cursorEl = document.getElementById('cursorSnippet');
    if (cursorEl) {
      cursorEl.textContent = isRemote
        ? JSON.stringify(
            {
              mcpServers: {
                designobo: {
                  url: mcpUrl,
                  headers: { Authorization: 'Bearer <DESIGNOBO_API_TOKEN>' },
                },
              },
            },
            null,
            2
          )
        : JSON.stringify({ mcpServers: { designobo: { url: mcpUrl } } }, null, 2);
    }

    const codexEl = document.getElementById('codexSnippet');
    if (codexEl) {
      codexEl.textContent = isRemote
        ? `codex mcp add designobo --url ${mcpUrl} --bearer-token-env-var DESIGNOBO_API_TOKEN`
        : `codex mcp add designobo --url ${mcpUrl}`;
    }

    const curlEl = document.getElementById('curlSnippet');
    if (curlEl) {
      curlEl.textContent = isRemote
        ? `curl -X PUT -H "Authorization: Bearer $DESIGNOBO_API_TOKEN" --data-binary @myscreen.html ${origin}/api/projects/${encodeURIComponent(activeProj)}/screens/myscreen.html`
        : `curl -X PUT --data-binary @myscreen.html ${origin}/api/projects/${encodeURIComponent(activeProj)}/screens/myscreen.html`;
    }
  }

  function generateInferPrompt() {
    const mode = inferMode ? inferMode.value : 'live-dom';
    const srcDir = inferSourceDir.value.trim() || '/path/to/project';
    const targetProj = inferTargetProject.value.trim() || currentProject;
    const focus = inferFeatures.value.trim();
    const appUrl = inferAppUrl ? inferAppUrl.value.trim() : '';
    const origin = window.location.origin;
    const mcpUrl = `${origin}/mcp/sse`;
    const cur = getActiveProjectObj();
    const lastCommit = cur && cur.source && cur.source.commit ? cur.source.commit : '';

    const diffStep = lastCommit
      ? `\n   - Previous Designobo baseline commit: ${lastCommit}\n   - Run \`git -C "${srcDir}" log --oneline ${lastCommit}..HEAD\` to see what changed since the last capture and refresh any affected screens.`
      : '';

    const gitMetaStep = `1. Record git provenance from ${srcDir}:
   - Run:
     git -C "${srcDir}" rev-parse HEAD
     git -C "${srcDir}" rev-parse --abbrev-ref HEAD
     git -C "${srcDir}" show -s --format=%cI HEAD
     git -C "${srcDir}" show -s --format=%s HEAD
     git -C "${srcDir}" remote get-url origin
     git -C "${srcDir}" status --porcelain${diffStep}`;

    const discoveryScope = focus
      ? `Focus on: ${focus} — and also check the code for any related sub-views or interactive states.`
      : `Auto-discover ALL screens and meaningful UI states across the codebase.`;

    const discoveryStep = `2. Inspect the codebase at ${srcDir} to map every screen AND screen state:
   - ${discoveryScope}
   - Read routes/pages, view templates/components, modals/dialogs/drawers, conditional UI branches, error/empty/loading states, auth/permission gates, E2E specs, and seed/fixture data.
   - List each distinct screen and state you find (for example: default view, populated state, validation/error state, confirmation/receipt modal, admin/locked dialog, empty state) before capturing.`;

    const stylingRule = `Styling & framework rule (strictly agnostic):
   - Preserve the codebase's own CSS, design tokens, typography, and markup 1:1 — whatever styling system the project actually uses (vanilla CSS, CSS custom properties, CSS Modules, Sass, Bootstrap, UnoCSS, styled-components, etc.).
   - Never rewrite or reskin the app into a different CSS framework.`;

    if (mode === 'live-dom') {
      const urlNote = appUrl
        ? `Connect to the running app at ${appUrl}`
        : `Start the app's local dev/preview server in ${srcDir} (check package.json / README) and note its URL`;
      return `You are connected to the Designobo real-time design canvas MCP server (${mcpUrl}).

Task: Inspect ${srcDir} to discover all screens and UI states, then capture them with 1:1 visual parity into Designobo project "${targetProj}".

${stylingRule}

${gitMetaStep}
${discoveryStep}
3. Capture every discovered screen & state with 1:1 fidelity:
   - ${urlNote}.
   - Write a temporary Playwright capture manifest JSON listing each discovered screen and the exact interaction steps (click, fill, select, check, press, evaluate, waitFor, optional viewport/colorScheme) needed to reach each UI state, e.g.:
     [
       { "name": "home.html", "route": "/", "title": "Home" },
       { "name": "error-state.html", "route": "/", "state": "validation-error", "steps": [{ "click": "#submit" }, { "waitFor": ".error" }] }
     ]
   - Run Designobo's capture CLI so Chromium serializes the real rendered DOM + inlined active stylesheets, strips runtime scripts, embeds <meta name="designobo:*"> provenance, and pushes straight to Designobo:
     node scripts/capture-screens.mjs \\
       --url ${appUrl || 'http://localhost:3000'} \\
       --repo "${srcDir}" \\
       --manifest /tmp/designobo-manifest.json \\
       --push ${origin} \\
       --project ${targetProj}
   - If any discovered screen/state cannot be driven live in Chromium, extract its real CSS + template markup verbatim from source and push via MCP \`save_screen\` with \`capture_mode="static-extract"\` and full git provenance:
     save_screen(
       project="${targetProj}",
       name="<screen-or-state>.html",
       html="<standalone-1-to-1-html>",
       source_repo="<owner/repo>",
       source_repo_url="<https://github.com/owner/repo>",
       source_branch="<branch>",
       source_commit="<full-HEAD-sha>",
       source_commit_date="<ISO-8601-commit-date>",
       source_commit_title="<commit-subject>",
       source_route="<route [state]>",
       capture_mode="live-dom" | "static-extract",
       source_dirty=<true|false>
     )
4. Verify all discovered screens & states appear cleanly in Designobo with matching commit metadata.`;
    }

    if (mode === 'static-extract') {
      return `You are connected to the Designobo real-time design canvas MCP server (${mcpUrl}).

Task: Inspect ${srcDir} to discover all screens and UI states, extract them statically with 1:1 parity (no running server), and push them to Designobo project "${targetProj}".

${stylingRule}

${gitMetaStep}
${discoveryStep}
3. For each discovered screen & state, assemble a self-contained HTML document:
   - Inline the project's actual CSS / design tokens verbatim inside <style>.
   - Copy the real HTML/template/component structure, copy, IDs, and data-testid attributes verbatim, filling dynamic expressions with realistic seed/fixture data from the repo.
4. Push each screen via MCP with full git provenance:
   save_screen(
     project="${targetProj}",
     name="<screen-or-state>.html",
     html="<verbatim-extracted-html>",
     source_repo="<owner/repo>",
     source_repo_url="<https://github.com/owner/repo>",
     source_branch="<branch>",
     source_commit="<full-HEAD-sha>",
     source_commit_date="<ISO-8601-commit-date>",
     source_commit_title="<commit-subject>",
     source_route="<route [state]>",
     capture_mode="static-extract",
     source_dirty=<true|false>
   )`;
    }

    return `You are connected to the Designobo real-time design canvas MCP server (${mcpUrl}).

Task: Inspect specs, docs, or tests in ${srcDir} to identify all screens and UI states, and build standalone interactive prototypes for Designobo project "${targetProj}".

${stylingRule}

${gitMetaStep}
${discoveryStep}
3. For each identified screen & state, build a self-contained HTML document using the repo's existing CSS tokens if present (or clean semantic inline <style> CSS otherwise), preserving all asserted IDs and data-testid selectors.
4. Push each screen via MCP with git provenance:
   save_screen(
     project="${targetProj}",
     name="<screen-or-state>.html",
     html="<complete-html>",
     source_repo="<owner/repo>",
     source_repo_url="<https://github.com/owner/repo>",
     source_branch="<branch>",
     source_commit="<full-HEAD-sha>",
     source_commit_date="<ISO-8601-commit-date>",
     source_commit_title="<commit-subject>",
     source_route="<route [state]>",
     capture_mode="prototype",
     source_dirty=<true|false>
   )`;
  }

  function updateInferPrompt() {
    if (inferAppUrlGroup && inferMode) {
      inferAppUrlGroup.hidden = inferMode.value !== 'live-dom';
    }
    if (inferBaselineHint) {
      const cur = getActiveProjectObj();
      if (cur && cur.source && cur.source.commit) {
        const sha = shortSha(cur.source.commit) + (cur.source.dirty ? '*' : '');
        const dateStr = formatShortDate(cur.source.commitDate || cur.source.inferredAt);
        inferBaselineHint.textContent = `Last recorded baseline: @${sha}${dateStr ? ` (${dateStr})` : ''} — generated prompt includes a git diff check from this commit.`;
        inferBaselineHint.hidden = false;
      } else {
        inferBaselineHint.hidden = true;
      }
    }
    if (inferPromptPreview) {
      inferPromptPreview.textContent = generateInferPrompt();
    }
  }

  [inferMode, inferAppUrl, inferSourceDir, inferTargetProject, inferFeatures].forEach((input) => {
    if (input) {
      input.addEventListener('input', updateInferPrompt);
      input.addEventListener('change', updateInferPrompt);
    }
  });

  function openAgentModal(section = 'connect') {
    updateConnectSnippets();
    if (inferTargetProject) inferTargetProject.value = currentProject;
    const cur = getActiveProjectObj();
    if (inferSourceDir && cur && cur.source && cur.source.repo && inferSourceDir.value === '/path/to/your-project') {
      inferSourceDir.value = cur.source.repo;
    }
    updateInferPrompt();
    switchAgentSection(section);
    openModal(connectModal);
    if (isMobileDrawerMode()) toggleSidebar(false);
  }

  function switchAgentSection(section) {
    document.querySelectorAll('#agentModalTabs .modal-section-tab').forEach((btn) => {
      const active = btn.dataset.section === section;
      btn.classList.toggle('active', active);
      btn.setAttribute('aria-selected', String(active));
    });
    document.getElementById('sectionConnect').hidden = section !== 'connect';
    document.getElementById('sectionInfer').hidden = section !== 'infer';
  }

  document.querySelectorAll('#agentModalTabs .modal-section-tab').forEach((btn) => {
    btn.addEventListener('click', () => switchAgentSection(btn.dataset.section));
  });

  btnOpenConnectModal.addEventListener('click', () => openAgentModal('connect'));
  if (btnEmptyConnect) btnEmptyConnect.addEventListener('click', () => openAgentModal('connect'));
  btnCloseConnectModal.addEventListener('click', () => closeModal(connectModal));

  const tabButtons = document.querySelectorAll('#mcpTabs button');
  tabButtons.forEach((btn) => {
    btn.addEventListener('click', () => {
      tabButtons.forEach((b) => {
        b.classList.remove('active');
        b.setAttribute('aria-selected', 'false');
      });
      btn.classList.add('active');
      btn.setAttribute('aria-selected', 'true');
      const target = btn.dataset.tab;
      document.querySelectorAll('.tab-pane').forEach((pane) => {
        pane.hidden = true;
      });
      const activePane = document.getElementById('tab' + target.charAt(0).toUpperCase() + target.slice(1));
      if (activePane) activePane.hidden = false;
    });
  });

  document.querySelectorAll('[data-copy-target]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const el = document.getElementById(btn.dataset.copyTarget);
      if (!el) return;
      navigator.clipboard.writeText(el.textContent).then(() => {
        const prev = btn.textContent;
        btn.textContent = 'Copied';
        setTimeout(() => {
          btn.textContent = prev;
        }, 1500);
        showToast({ title: 'Copied snippet', body: escapeHtml(el.textContent.slice(0, 56)) + '…' });
      });
    });
  });

  if (btnCopyInferPrompt) {
    btnCopyInferPrompt.addEventListener('click', () => {
      navigator.clipboard.writeText(generateInferPrompt()).then(() => {
        showToast({
          title: 'Copied agent prompt',
          body: 'Paste into Claude Code, Cursor, or Codex to start inferring screens.',
        });
        closeModal(connectModal);
      });
    });
  }

  // =========================================================================
  // 9. Project Creation & Edit Modals (Inline Validation, Zero alert())
  // =========================================================================
  btnCreateProject.addEventListener('click', () => {
    newProjectError.hidden = true;
    inputNewProjectOrg.value = currentOrg !== 'all' ? currentOrg : 'samples';
    openModal(newProjectModal, inputNewProjectID);
  });

  btnCloseNewProjectModal.addEventListener('click', () => closeModal(newProjectModal));
  btnCancelNewProject.addEventListener('click', () => closeModal(newProjectModal));

  newProjectForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = inputNewProjectID.value.trim().toLowerCase().replace(/[^a-z0-9-_]/g, '-');
    const name = inputNewProjectName.value.trim() || id;
    let org = inputNewProjectOrg.value.trim();
    if (!org) org = currentOrg !== 'all' ? currentOrg : 'samples';

    if (!id) {
      newProjectError.textContent = 'Enter a project slug (letters, numbers, hyphens).';
      newProjectError.hidden = false;
      inputNewProjectID.focus({ preventScroll: true });
      return;
    }
    newProjectError.hidden = true;

    try {
      const res = await fetch('/api/projects', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id, name, org }),
      });
      if (!res.ok) throw new Error(await res.text());
      closeModal(newProjectModal);
      inputNewProjectID.value = '';
      inputNewProjectName.value = '';
      inputNewProjectOrg.value = '';
      currentProject = id;
      currentOrg = org;
      await loadProjects(true);
      showToast({ title: 'Project created', body: `"${escapeHtml(name)}" added under "${escapeHtml(org)}".` });
    } catch (err) {
      newProjectError.textContent = 'Failed to create project: ' + err.message;
      newProjectError.hidden = false;
    }
  });

  btnEditProject.addEventListener('click', () => {
    const cur = projects.find((p) => p.id === currentProject);
    if (!cur) return;
    editProjectError.hidden = true;
    inputEditProjectID.value = cur.id;
    inputEditProjectName.value = cur.name || cur.id;
    inputEditProjectOrg.value = cur.org || 'samples';
    openModal(editProjectModal, inputEditProjectName);
  });

  btnCloseEditProjectModal.addEventListener('click', () => closeModal(editProjectModal));
  btnCancelEditProject.addEventListener('click', () => closeModal(editProjectModal));

  editProjectForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    const name = inputEditProjectName.value.trim();
    const org = inputEditProjectOrg.value.trim() || 'samples';
    if (!name) {
      editProjectError.textContent = 'Display name cannot be empty.';
      editProjectError.hidden = false;
      inputEditProjectName.focus({ preventScroll: true });
      return;
    }
    editProjectError.hidden = true;

    try {
      const res = await fetch(`/api/projects/${encodeURIComponent(currentProject)}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, org }),
      });
      if (!res.ok) throw new Error(await res.text());
      closeModal(editProjectModal);
      currentOrg = org;
      await loadProjects(false);
      showToast({ title: 'Project updated', body: `"${escapeHtml(name)}" saved in "${escapeHtml(org)}".` });
    } catch (err) {
      editProjectError.textContent = 'Failed to update project: ' + err.message;
      editProjectError.hidden = false;
    }
  });

  // =========================================================================
  // 10. New Screen Modal
  // =========================================================================
  function openNewScreenModal() {
    newScreenError.hidden = true;
    openModal(newScreenModal, inputScreenName);
  }

  btnNewScreen.addEventListener('click', openNewScreenModal);
  if (btnEmptyNewScreen) btnEmptyNewScreen.addEventListener('click', openNewScreenModal);
  btnCloseNewScreenModal.addEventListener('click', () => closeModal(newScreenModal));
  btnCancelNewScreen.addEventListener('click', () => closeModal(newScreenModal));

  newScreenForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    let name = inputScreenName.value.trim();
    if (!name) {
      newScreenError.textContent = 'Enter a filename, e.g., dashboard.html.';
      newScreenError.hidden = false;
      inputScreenName.focus({ preventScroll: true });
      return;
    }
    if (!name.endsWith('.html')) name += '.html';
    newScreenError.hidden = true;

    const html = templates[selectTemplate.value] || templates.blank;
    try {
      const res = await fetch(
        `/api/projects/${encodeURIComponent(currentProject)}/screens/${encodeURIComponent(name)}`,
        {
          method: 'PUT',
          headers: { 'Content-Type': 'text/html' },
          body: html,
        }
      );
      if (!res.ok) throw new Error(await res.text());
      closeModal(newScreenModal);
    } catch (err) {
      newScreenError.textContent = 'Failed to create screen: ' + err.message;
      newScreenError.hidden = false;
    }
  });

  // =========================================================================
  // 11. Keyboard Shortcuts (⌘B Sidebar, Esc Close, F Fit, 0 Reset)
  // =========================================================================
  window.addEventListener('keydown', (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'b') {
      e.preventDefault();
      toggleSidebar();
      return;
    }
    if (e.key === 'Escape') {
      closeAllModals();
      if (isMobileDrawerMode()) toggleSidebar(false);
      return;
    }
    if (
      document.querySelector('.modal-overlay.open') ||
      ['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName)
    ) {
      return;
    }
    if (e.key.toLowerCase() === 'f') {
      e.preventDefault();
      fitCanvas();
    } else if (e.key === '0') {
      e.preventDefault();
      scale = 1;
      panX = 24;
      panY = 16;
      updateTransform();
    } else if (e.key === '=' || e.key === '+') {
      e.preventDefault();
      scale = Math.min(scale * 1.15, 2.5);
      updateTransform();
    } else if (e.key === '-') {
      e.preventDefault();
      scale = Math.max(scale / 1.15, 0.25);
      updateTransform();
    }
  });

  function escapeHtml(str) {
    if (!str) return '';
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  // Initialize
  initTheme();
  initSidebarState();
  updateTransform();
  loadProjects(true);
  connectSSE();
})();
