(() => {
  'use strict';
  const D = window.REPORT_DATA || {};
  const $ = id => document.getElementById(id);
  const esc = v => String(v ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const cases = Array.isArray(D.cases) ? D.cases : [];
  const stats = D.stats || {};
  const statusText = {passed:'通过',failed:'失败',broken:'异常',skipped:'跳过',unknown:'未知'};
  const statusIcon = {passed:'✓',failed:'×',broken:'!',skipped:'↷',unknown:'?' };
  const ms = n => { n=Number(n)||0; if(n<1000)return `${n}ms`; if(n<60000)return `${(n/1000).toFixed(n%1000?1:0)}s`; return `${Math.floor(n/60000)}m ${Math.floor(n%60000/1000)}s`; };
  const set = (id, html) => { if($(id)) $(id).innerHTML=html; };
  const getStatus = s => statusText[s] ? s : 'unknown';
  const statusBadge = s => `<span class="status-badge status-${s}"><i>${statusIcon[s]}</i>${statusText[s]}</span>`;
  const caseRow = c => { const s=getStatus(c.status); return `<div class="case-row status-${s}">${statusBadge(s)}<span class="case-name" title="${esc(c.name)}">${esc(c.name)}</span><span class="case-meta">${ms(c.duration)}</span></div>`; };
  function groupBy(items, keyFn){const m=new Map();items.forEach(x=>{const k=keyFn(x)||'未分类';if(!m.has(k))m.set(k,[]);m.get(k).push(x)});return m;}
  function renderSummary(){
    const total=Number(stats.total ?? cases.length), passed=Number(stats.passed||0), failed=Number(stats.failed||0), broken=Number(stats.broken||0), skipped=Number(stats.skipped||0), rate=Number(stats.rate ?? (total?(passed/total*100):0));
    [['total',total],['passed',passed],['failed',failed],['broken',broken],['skipped',skipped],['rate',`${rate.toFixed(0)}%`]].forEach(([id,v])=>{if($(id))$(id).textContent=v});
    if($('reportTitle'))$('reportTitle').textContent=D.title||'测试报告'; if($('reportTitleInline'))$('reportTitleInline').textContent=D.title||'自动化测试报告';
    if($('dateRange'))$('dateRange').textContent=D.generatedAt?new Date(D.generatedAt).toLocaleString():'报告生成时间未知';
    if($('duration'))$('duration').textContent=`执行耗时 ${ms(D.duration)}`;
    if($('buildVersion')) $('buildVersion').textContent=`goreport v${D.version||'dev'} · ${D.buildDate||''}`;
    if($('buildMeta')) { $('buildMeta').textContent='纯 Go 生成 · 静态 HTML · 无 Java 依赖'; $('buildMeta').title=D.gitCommit?`Git commit: ${D.gitCommit}`:'当前构建无 Git commit 信息'; }
    if($('donut'))$('donut').style.background=`conic-gradient(var(--green) 0 ${Math.max(0,Math.min(100,rate))}%, #e9edf1 ${Math.max(0,Math.min(100,rate))}% 100%)`;
    set('legend',[['passed',passed],['failed',failed],['broken',broken],['skipped',skipped]].map(([s,n])=>`<span class="status-count">${statusBadge(s)}<b>${n}</b></span>`).join(''));
    set('recentCases',cases.slice().sort((a,b)=>(b.stop||0)-(a.stop||0)).slice(0,8).map(caseRow).join('')||'<div class="empty-state">暂无测试用例</div>');
    set('statusBars',barHTML([['通过',passed,'green'],['失败',failed,'red'],['异常',broken,'orange'],['跳过',skipped,'gray']],total));
    set('graphBars',barHTML([['通过',passed,'green'],['失败',failed,'red'],['异常',broken,'orange'],['跳过',skipped,'gray']],total));
  }
  function barHTML(rows,total){return rows.map(([name,n,color])=>`<div class="bar-row"><span>${name}</span><div class="bar-track"><div class="bar-fill" style="--c:var(--${color});width:${total?100*n/total:0}%"></div></div><b>${n}</b></div>`).join('')}
  function renderTree(target, items, keyFn){
    const groups=groupBy(items,keyFn); let html='';
    for(const [name,list] of groups){const counts=['passed','failed','broken','skipped'].map(s=>[s,list.filter(c=>getStatus(c.status)===s).length]).filter(x=>x[1]);
      html+=`<div class="tree-group"><div class="tree-group-head"><span class="tree-caret">▾</span><span class="tree-group-name">${esc(name)}</span><span class="tree-counts">${counts.map(([s,n])=>`<span class="count-pill ${s}" title="${statusText[s]}">${statusIcon[s]} ${n}</span>`).join('')}<span class="count-pill">${list.length}</span></span></div><div class="tree-children">${list.map((c,i)=>renderCase(c,i)).join('')}</div></div>`;
    }
    set(target,html||'<div class="empty-state">没有匹配的测试用例</div>');
  }
  function renderAttachment(a){
    const name=esc(a.name||a.source||'附件'), type=String(a.type||'').toLowerCase(), src=esc(a.source||'#');
    if(type.startsWith('image/')) return `<div class="attachment-card image-attachment"><div class="attachment-name">▧ ${name}</div><a href="${src}" target="_blank" rel="noopener"><img loading="lazy" src="${src}" alt="${name}"></a></div>`;
    if(type==='text/html' || type==='application/xhtml+xml') return `<details class="inline-attachment html-attachment"><summary>▣ ${name} <span>HTML 页面预览</span></summary><div class="attachment-actions"><a href="${src}" target="_blank" rel="noopener">新窗口打开</a></div>${a.content?`<iframe sandbox="allow-scripts" loading="lazy" srcdoc="${esc(a.content)}"></iframe>`:`<p class="muted">HTML 文件未内嵌，请新窗口打开。</p>`}</details>`;
    if(type.startsWith('text/') || type==='application/json' || type==='application/xml' || type==='application/javascript') {
      const isLog=/console|stdout|stderr|log/i.test(String(a.name||''));
      return `<details class="inline-attachment text-attachment ${isLog?'console-attachment':''}"><summary>${isLog?'▤ Console Log':'▤ '+name}<span>${a.size?`${(a.size/1024).toFixed(1)} KB`:''} · 点击展开</span></summary><div class="attachment-actions">${a.content?`<button type="button" data-copy-text="${esc(a.content)}">复制内容</button>`:''}<a href="${src}" target="_blank" rel="noopener">原文件</a></div>${a.content?`<pre>${esc(a.content)}</pre>`:`<p class="muted">文件未内嵌，请打开原文件。</p>`}</details>`;
    }
    return `<a class="attachment-link" href="${src}" target="_blank" rel="noopener">↗ ${name} ${a.size?`(${(a.size/1024).toFixed(1)} KB)`:''}</a>`;
  }
  function renderSteps(items){
    return (items||[]).map(st=>{const s=getStatus(st.status);return `<li><b class="step-name">${esc(st.name)}</b> ${statusBadge(s)} <span class="muted step-duration">${ms(st.duration)}</span>${st.error?`<div class="error-box">${esc(st.error)}</div>`:''}${st.attachments?.length?`<div class="attachment-list">${st.attachments.map(renderAttachment).join('')}</div>`:''}${st.steps?.length?`<ol class="step-list">${renderSteps(st.steps)}</ol>`:''}</li>`}).join('');
  }
  function renderCase(c,i){const s=getStatus(c.status), steps=renderSteps(c.steps), attachments=(c.attachments||[]).map(renderAttachment).join('');
    const error=c.error||c.trace;
    return `<div class="tree-case status-${s}"><div class="tree-case-head">${statusBadge(s)}<span class="tree-case-order">#${i+1}</span><span class="tree-case-name" title="${esc(c.fullName||c.name)}">${esc(c.name||'未命名用例')}</span><span class="tree-case-duration">${ms(c.duration)}</span><span class="tree-caret">⌄</span></div><div class="tree-case-detail"><div class="detail-grid"><span class="detail-label">完整名称</span><span class="detail-value">${esc(c.fullName||c.name)}</span><span class="detail-label">状态</span><span class="detail-value">${statusBadge(s)}</span><span class="detail-label">所属套件</span><span class="detail-value">${esc(c.suite||'未分类')}</span><span class="detail-label">主机 / 设备</span><span class="detail-value">${esc(c.host||'—')}</span><span class="detail-label">执行耗时</span><span class="detail-value">${ms(c.duration)}</span></div>${steps?`<h4>执行步骤</h4><ol class="step-list">${steps}</ol>`:''}${error?`<div class="error-box"><b>错误信息</b><pre>${esc([c.error,c.trace].filter(Boolean).join('\n\n'))}</pre></div>`:''}${attachments?`<h4>测试附件</h4><div class="attachment-list attachment-stack">${attachments}</div>`:''}</div></div>`;
  }

  function renderAdvanced(){
    const history=Array.isArray(D.history)?D.history:[];
    const current=history[history.length-1], previous=history[history.length-2];
    const pct=n=>`${(Number(n)||0).toFixed(1)}%`;
    const delta=(a,b)=>{const v=(Number(a)||0)-(Number(b)||0);return `${v>0?'+':''}${v.toFixed(1)} 个百分点`};
    const summary=(D.summary||[]).map(x=>`<li>${esc(x)}</li>`).join('');
    set('autoSummary',summary?`<ul class="summary-bullets">${summary}</ul>`:'<div class="empty-state">暂无总结</div>');
    if(history.length){
      const rows=history.slice(-8).map((r,i)=>{const st=r.stats||{};return `<div class="trend-row"><span>${new Date(r.generatedAt).toLocaleString()}</span><span>${Number(st.total)||0} 用例</span><b>${pct(st.rate)}</b><span class="trend-counts">✓ ${st.passed||0}　× ${(st.failed||0)+(st.broken||0)}</span></div>`}).reverse();
      set('trendPreview',rows.join(''));
      let compare='<div class="muted">当前仅有一次报告记录，后续使用相同输出目录重新生成报告即可形成历史对比。</div>';
      if(previous&&current){const a=previous.stats||{},b=current.stats||{};compare=`<div class="compare-head"><span>指标</span><b>上次</b><b>本次</b><b>变化</b></div>${[['总用例','total'],['通过','passed'],['失败','failed'],['异常','broken'],['跳过','skipped']].map(([n,k])=>`<div class="compare-row"><span>${n}</span><b>${a[k]||0}</b><b>${b[k]||0}</b><span>${(Number(b[k])||0)-(Number(a[k])||0)>0?'+':''}${(Number(b[k])||0)-(Number(a[k])||0)}</span></div>`).join('')}<div class="compare-row"><span>通过率</span><b>${pct(a.rate)}</b><b>${pct(b.rate)}</b><strong>${delta(b.rate,a.rate)}</strong></div>`}
      set('historyCompare',compare);
    }else{set('trendPreview','<div class="empty-state">暂无历史数据</div>');set('historyCompare','<div class="empty-state">暂无历史数据</div>')}
    const flaky=Array.isArray(D.flaky)?D.flaky:[];
    set('flakyList',flaky.length?flaky.map(x=>`<div class="flaky-row"><div><b>${esc(x.name||x.key)}</b><small>${esc(x.key)}</small></div><span>${x.runs} 次执行</span><span>通过 ${x.passed} / 失败 ${x.failed}</span><strong>${pct(x.stability)} 稳定性</strong></div>`).join(''):'<div class="empty-state">暂无疑似偶发失败用例。至少积累 3 次历史执行且出现过成功与失败切换后才会显示。</div>');
    const devices=Array.isArray(D.devices)?D.devices:[];
    set('deviceList',devices.length?devices.map(d=>{const connected=d.adbConnected===true?'已连接':d.adbConnected===false?'未连接':'未知';const battery=d.batteryPercent==null?'—':`${d.batteryPercent}%`;const temp=d.temperatureC==null?'—':`${d.temperatureC}℃`;const rate=d.tests?`${(100*d.passed/d.tests).toFixed(1)}%`:'—';return `<article class="panel device-card"><div class="device-head"><b>${esc(d.name||d.model||d.ip||d.id||'Android 设备')}</b><span class="device-state ${d.adbConnected===false?'bad':''}">${connected}</span></div><div class="device-model">${esc([d.model,d.androidVersion,d.ip].filter(Boolean).join(' · ')||'未提供设备型号信息')}</div><div class="device-metrics"><span>电量<strong>${battery}</strong></span><span>温度<strong>${temp}</strong></span><span>用例<strong>${d.tests||0}</strong></span><span>通过率<strong>${rate}</strong></span><span>离线次数<strong>${d.offlineCount||0}</strong></span></div>${d.updatedAt?`<small class="muted">更新：${esc(d.updatedAt)}</small>`:''}</article>`}).join(''):'<div class="panel empty-state">暂无设备健康数据。请在 allure-results 目录添加 goreport-devices.json，或为用例添加 device / deviceIp / deviceModel 标签。</div>');
  }

  function renderWidgets(){
    const suites=groupBy(cases,c=>c.parentSuite||c.suite||'未分类');
    set('suiteCount',`${suites.size} 项`); set('suitePreview',[...suites].slice(0,5).map(([n,a])=>`<div class="widget-row"><span class="row-name">${esc(n)}</span><span class="mini-bar"><i style="width:${a.length?100*a.filter(c=>c.status==='passed').length/a.length:0}%"></i></span><span class="row-value">${a.length}</span></div>`).join('')||'<div class="empty-state">暂无套件</div>');
    const env=D.environment||{}; const envEntries=Object.entries(env); set('envPreview',envEntries.slice(0,5).map(([k,v])=>`<div class="widget-row"><span class="row-name">${esc(k)}</span><span class="row-value">${esc(v)}</span></div>`).join('')||'<div class="empty-state">暂无环境信息</div>');
    set('envAll',kvHTML(env)); set('executor',kvHTML(D.executor||{})); set('executorPreview',Object.entries(D.executor||{}).slice(0,5).map(([k,v])=>`<div class="widget-row"><span class="row-name">${esc(k)}</span><span class="row-value">${esc(v)}</span></div>`).join('')||'<div class="empty-state">暂无运行器信息</div>');
    const cats=D.categories||[];set('categoryCount',`${cats.length} 项`);set('categoryPreview',cats.slice(0,5).map(c=>`<div class="widget-row"><span class="row-name">${esc(c.name||c.message||'未分类')}</span><span class="row-value">${esc(c.matched||c.count||'')}</span></div>`).join('')||'<div class="empty-state">暂无失败类别</div>');
    set('categoryCards',cats.map(c=>`<article class="category-card"><strong>${esc(c.name||'未分类')}</strong><p>${esc(c.message||c.description||'')}</p><small class="muted">${esc(c.matched||c.count||'')}</small></article>`).join('')||'<div class="empty-state">暂无失败类别</div>');
    const behaviors=groupBy(cases,c=>(c.labels||[]).find(x=>x.name==='feature')?.value||c.feature||'未分类');set('behaviorCount',`${behaviors.size} 项`);set('behaviorPreview',[...behaviors].slice(0,5).map(([n,a])=>`<div class="widget-row"><span class="row-name">${esc(n)}</span><span class="row-value">${a.length}</span></div>`).join('')||'<div class="empty-state">暂无功能标签</div>');
    renderTree('behaviorTree',cases,c=>(c.labels||[]).filter(x=>['epic','feature','story'].includes(x.name)).map(x=>`${x.name}: ${x.value}`).join(' / ')||c.feature||'未分类');
    renderTree('packageTree',cases,c=>c.package||((c.labels||[]).find(x=>x.name==='package')||{}).value||'未标注 package');
    const longest=cases.slice().sort((a,b)=>(b.duration||0)-(a.duration||0)).slice(0,7),max=Math.max(1,...longest.map(c=>c.duration||0));set('durationBars',longest.map(c=>`<div class="duration-row"><span title="${esc(c.name)}">${esc(c.name)}</span><div class="duration-track"><i style="width:${100*(c.duration||0)/max}%"></i></div><b>${ms(c.duration)}</b></div>`).join('')||'<div class="empty-state">暂无数据</div>');
    set('timelineChart',cases.map(c=>`<div class="timeline-column" style="--c:var(--${c.status==='passed'?'green':c.status==='failed'?'red':c.status==='broken'?'orange':'gray'});height:${Math.max(5,100*(c.duration||0)/Math.max(1,...cases.map(x=>x.duration||0)))}%" data-name="${esc(c.name)}"></div>`).join(''));
    set('timelineList',cases.slice().sort((a,b)=>(a.start||0)-(b.start||0)).map(c=>{const s=getStatus(c.status);return `<div class="timeline-item status-${s}"><span class="muted">${c.start?new Date(c.start).toLocaleTimeString():'—'}</span><i class="timeline-dot"></i><span class="timeline-name">${esc(c.name)} ${statusBadge(s)}</span><b>${ms(c.duration)}</b></div>`}).join('')||'<div class="empty-state">暂无时间线数据</div>');
  }
  function kvHTML(obj){const e=Object.entries(obj||{});return e.map(([k,v])=>`<div class="kv-row"><span class="kv-key">${esc(k)}</span><span class="kv-value">${esc(v)}</span></div>`).join('')||'<div class="empty-state">暂无数据</div>'}
  function applyFilters(){const q=($('caseSearch')?.value||'').toLowerCase(),s=$('caseStatus')?.value||'all';const filtered=cases.filter(c=>(s==='all'||c.status===s)&&[c.name,c.fullName,c.suite,c.host,c.error].join(' ').toLowerCase().includes(q));renderTree('suiteTree',filtered,c=>c.parentSuite||c.suite||'未分类');}
  function toast(message){const el=$('toast');if(!el)return;el.textContent=message;el.classList.add('show');setTimeout(()=>el.classList.remove('show'),1800)}
  function fallbackCopy(value){const t=document.createElement('textarea');t.value=value;document.body.appendChild(t);t.select();try{document.execCommand('copy');toast('已复制')}catch(_){toast('复制失败，请手动选择')}t.remove()}
  function showPage(id, updateHash=true){
    const page=$(id);
    if(!page || !page.classList.contains('page')) return false;
    document.querySelectorAll('.page').forEach(p=>p.classList.toggle('active',p===page));
    document.querySelectorAll('#nav a[data-page]').forEach(a=>{
      const active=a.dataset.page===id;
      a.classList.toggle('active',active);
      if(active) a.setAttribute('aria-current','page'); else a.removeAttribute('aria-current');
    });
    if(updateHash && location.hash!==`#${id}`) history.replaceState(null,'',`#${id}`);
    $('sidebar')?.classList.remove('open');
    window.scrollTo({top:0,behavior:'auto'});
    return true;
  }
  // 导航栏单独绑定，避免其他组件的事件代理影响菜单点击。
  $('nav')?.addEventListener('click',e=>{
    const link=e.target.closest('a[data-page]');
    if(!link || !$('nav')?.contains(link)) return;
    e.preventDefault();
    showPage(link.dataset.page);
  });
  // 首页卡片中的“显示所有 / 查看全部”入口。
  document.addEventListener('click',e=>{
    const go=e.target.closest('[data-goto]');
    if(go){e.preventDefault();showPage(go.dataset.goto);return;}
    const group=e.target.closest('.tree-group-head');
    if(group){group.parentElement.classList.toggle('collapsed');return;}
    const head=e.target.closest('.tree-case-head');
    if(head) head.parentElement.classList.toggle('open');
    const copy=e.target.closest('[data-copy-text]');
    if(copy){const value=copy.getAttribute('data-copy-text')||''; if(navigator.clipboard?.writeText){navigator.clipboard.writeText(value).then(()=>toast('已复制日志内容')).catch(()=>fallbackCopy(value));}else fallbackCopy(value);}
  });
  // 支持浏览器前进/后退和直接打开 #behaviors 等页面链接。
  window.addEventListener('hashchange',()=>showPage((location.hash||'#overview').slice(1),false));
  $('caseSearch')?.addEventListener('input',applyFilters);$('caseStatus')?.addEventListener('change',applyFilters);
  $('quickSearch')?.addEventListener('input',()=>{const q=$('quickSearch').value.toLowerCase();set('recentCases',cases.filter(c=>[c.name,c.host,c.error].join(' ').toLowerCase().includes(q)).slice(0,20).map(caseRow).join('')||'<div class="empty-state">没有匹配结果</div>')});
  $('quickStatus')?.addEventListener('change',()=>{const s=$('quickStatus').value;set('recentCases',cases.filter(c=>s==='all'||c.status===s).slice(0,20).map(caseRow).join('')||'<div class="empty-state">没有匹配结果</div>')});
  $('expandAll')?.addEventListener('click',()=>document.querySelectorAll('.tree-group').forEach(x=>x.classList.remove('collapsed')));$('collapseAll')?.addEventListener('click',()=>document.querySelectorAll('.tree-group').forEach(x=>x.classList.add('collapsed')));
  $('themeBtn')?.addEventListener('click',()=>document.body.classList.toggle('dark'));$('menuBtn')?.addEventListener('click',()=>{const side=$('sidebar');side?.classList.toggle('open');$('menuBtn')?.setAttribute('aria-expanded',String(!!side?.classList.contains('open')))});document.addEventListener('keydown',e=>{if(e.key==='Escape')$('sidebar')?.classList.remove('open')});document.addEventListener('click',e=>{const side=$('sidebar'),menu=$('menuBtn');if(side?.classList.contains('open')&&!side.contains(e.target)&&!menu?.contains(e.target)){side.classList.remove('open');menu?.setAttribute('aria-expanded','false')}});$('printBtn')?.addEventListener('click',()=>window.print());
  const initial=(location.hash||'#overview').slice(1);renderSummary();renderAdvanced();renderWidgets();renderTree('suiteTree',cases,c=>c.parentSuite||c.suite||'未分类');if(document.getElementById(initial))showPage(initial);
})();
