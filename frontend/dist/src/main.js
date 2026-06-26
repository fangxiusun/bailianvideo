function showToast(msg, type) {
    type = type || 'info';
    const c = document.getElementById('toast-container');
    const t = document.createElement('div');
    t.className = 'toast toast-' + type;
    t.textContent = msg;
    c.appendChild(t);
    setTimeout(function(){ t.style.opacity='0'; setTimeout(function(){ t.remove(); },300); }, 3000);
}
function formatTime(ts) {
    if (!ts) return '-';
    return new Date(ts * 1000).toLocaleString('zh-CN');
}
function statusBadge(status) {
    const m = {queued:['badge-queued','排队中'],polling:['badge-polling','生成中'],success:['badge-success','已完成'],failed:['badge-failed','失败']};
    const p = m[status] || ['badge-queued', status];
    return '<span class="badge '+p[0]+'">'+p[1]+'</span>';
}
// Settings Page
var settingsConfig = {};
async function loadSettings() {
    try {
        settingsConfig = await bridge.LoadConfig();
        document.getElementById('cfg-api-host').value = settingsConfig.api_host || '';
        document.getElementById('cfg-api-token').value = settingsConfig.api_token || '';
        document.getElementById('cfg-minio-endpoint').value = settingsConfig.minio_endpoint || '';
        document.getElementById('cfg-minio-access').value = settingsConfig.minio_access_key || '';
        document.getElementById('cfg-minio-secret').value = settingsConfig.minio_secret_key || '';
        document.getElementById('cfg-minio-bucket').value = settingsConfig.minio_bucket || '';
        document.getElementById('cfg-minio-ssl').checked = settingsConfig.minio_use_ssl || false;
    } catch(e) { showToast('加载配置失败: '+e, 'error'); }
}
async function saveSettings() {
    var cfg = {
        api_host: document.getElementById('cfg-api-host').value.trim(),
        api_token: document.getElementById('cfg-api-token').value.trim(),
        minio_endpoint: document.getElementById('cfg-minio-endpoint').value.trim(),
        minio_access_key: document.getElementById('cfg-minio-access').value.trim(),
        minio_secret_key: document.getElementById('cfg-minio-secret').value.trim(),
        minio_bucket: document.getElementById('cfg-minio-bucket').value.trim(),
        minio_use_ssl: document.getElementById('cfg-minio-ssl').checked
    };
    try { await bridge.SaveConfig(cfg); settingsConfig=cfg; showToast('配置已保存','success'); }
    catch(e) { showToast('保存失败: '+e,'error'); }
}
async function testMinIO() {
    var cfg = {
        minio_endpoint: document.getElementById('cfg-minio-endpoint').value.trim(),
        minio_access_key: document.getElementById('cfg-minio-access').value.trim(),
        minio_secret_key: document.getElementById('cfg-minio-secret').value.trim(),
        minio_bucket: document.getElementById('cfg-minio-bucket').value.trim(),
        minio_use_ssl: document.getElementById('cfg-minio-ssl').checked
    };
    try { await bridge.TestMinIOConnection(cfg); showToast('MinIO连接测试成功!','success'); }
    catch(e) { showToast('MinIO连接失败: '+e,'error'); }
}
function toggleVis(inputId, el) {
    var inp = document.getElementById(inputId);
    if (inp.type === 'password') {
        inp.type = 'text';
        el.textContent = '🙈';
    } else {
        inp.type = 'password';
        el.textContent = '👁';
    }
}
function initSettingsPage() {
    var page = document.getElementById('page-settings');
    page.innerHTML = '<h2 style="margin-bottom:20px">⚙️ 设置</h2>'
    +'<div class="card"><div class="card-title">🌐 API 服务器配置</div>'
    +'<div class="form-group"><label>API 服务器地址</label><input type="text" id="cfg-api-host" placeholder="https://api.example.com"></div>'
    +'<div class="form-group"><label>API Token</label><div style="position:relative"><input type="password" id="cfg-api-token" placeholder="sk-xxxxxxx" style="padding-right:36px"><span onclick="toggleVis(\'cfg-api-token\',this)" style="position:absolute;right:8px;top:50%;transform:translateY(-50%);cursor:pointer;font-size:18px;user-select:none">👁</span></div></div></div>'
    +'<div class="card"><div class="card-title">📦 MinIO 存储配置</div>'
    +'<div class="form-row"><div class="form-group"><label>MinIO 地址</label><input type="text" id="cfg-minio-endpoint" placeholder="minio.example.com:9000 (不含http://)"></div>'
    +'<div class="form-group"><label>Bucket 名称</label><input type="text" id="cfg-minio-bucket" placeholder="my-bucket"></div></div>'
    +'<div class="form-row"><div class="form-group"><label>Access Key</label><input type="text" id="cfg-minio-access" placeholder="access key"></div>'
    +'<div class="form-group"><label>Secret Key</label><div style="position:relative"><input type="password" id="cfg-minio-secret" placeholder="secret key" style="padding-right:36px"><span onclick="toggleVis(\'cfg-minio-secret\',this)" style="position:absolute;right:8px;top:50%;transform:translateY(-50%);cursor:pointer;font-size:18px;user-select:none">👁</span></div></div></div>'
    +'<div class="form-group"><div class="toggle-wrap"><label class="toggle"><input type="checkbox" id="cfg-minio-ssl"><span class="toggle-slider"></span></label><span>使用 SSL</span></div></div>'
    +'<div style="display:flex;gap:8px;margin-top:8px"><button class="btn btn-primary" onclick="saveSettings()">💾 保存配置</button>'
    +'<button class="btn btn-outline" onclick="testMinIO()">🔗 测试MinIO连接</button></div></div>';
    loadSettings();
}
// Create Video Page
var currentModel = null;
var mediaItems = [];
async function initCreatePage() {
    var page = document.getElementById('page-create');
    page.innerHTML = '<h2 style="margin-bottom:20px">🎥 创建视频</h2>'
    +'<div class="form-row" style="grid-template-columns:1fr 340px;gap:20px;align-items:start"><div>'
    +'<div class="card"><div class="card-title">📝 基本设置</div>'
    +'<div class="form-group"><label>选择模型</label><select id="model-select"><option value="">-- 请选择模型 --</option></select></div>'
    +'<div id="model-info-box" class="model-info hidden"></div>'
    +'<div class="form-group mt-16"><label>Prompt（视频描述）</label>'
    +'<textarea id="prompt-input" rows="4" placeholder="请描述您想要生成的视频内容..."></textarea></div>'
+'<div class="form-group hidden" id="fg-negative-prompt"><label>反向提示词 (Negative Prompt)</label>'
+'<textarea id="negative-prompt-input" rows="2" placeholder="描述您不想在视频中出现的内容..."></textarea></div></div>'
    +'<div class="card"><div class="card-title">⚙️ 参数设置</div>'
    +'<div class="form-row-3"><div class="form-group"><label>分辨率</label><select id="param-resolution"></select></div>'
    +'<div class="form-group"><label>比例</label><select id="param-ratio"></select></div>'
    +'<div class="form-group"><label>时长（秒）</label><div id="duration-container"></div></div></div>'
    +'<div class="form-row-3"><div class="form-group"><label>随机种子 (留空=随机)</label><input type="number" id="param-seed" min="0" max="2147483647" placeholder="不设置"></div>'
    +'<div class="form-group" id="fg-watermark"><label>水印</label><div class="toggle-wrap mt-8"><label class="toggle"><input type="checkbox" id="param-watermark"><span class="toggle-slider"></span></label><span class="text-sm">添加水印</span></div></div>'
    +'<div class="form-group" id="fg-prompt-extend"><label>Prompt智能改写</label><div class="toggle-wrap mt-8"><label class="toggle"><input type="checkbox" id="param-prompt-extend" checked><span class="toggle-slider"></span></label><span class="text-sm">开启改写</span></div></div></div>'
    +'<div class="form-row-3"><div class="form-group hidden" id="fg-audio-setting"><label>声音控制</label><select id="param-audio-setting"><option value="auto">auto</option><option value="origin">origin</option></select></div>'
    +'<div class="form-group hidden" id="fg-audio"><label>有声视频</label><div class="toggle-wrap mt-8"><label class="toggle"><input type="checkbox" id="param-audio"><span class="toggle-slider"></span></label><span class="text-sm">生成有声</span></div></div>'
    +'<div class="form-group hidden" id="fg-shot-type"><label>镜头类型</label><select id="param-shot-type"><option value="single">单镜头</option><option value="multi">多镜头</option></select></div></div></div></div>'
    +'<div><div class="card"><div class="card-title">📎 媒体数据</div><div id="media-list" class="media-list"></div><div id="add-media-area" class="add-media-area mt-8"></div></div>'
    +'<div style="margin-top:16px"><button class="btn btn-primary btn-lg" style="width:100%" onclick="submitVideoTask()">🚀 生成视频</button></div></div></div>';
    try {
        var names = await bridge.GetModelNames();
        var sel = document.getElementById('model-select');
        names.forEach(function(n){ var o=document.createElement('option'); o.value=n; o.textContent=n; sel.appendChild(o); });
        sel.addEventListener('change', onModelChange);
    } catch(e) { showToast('加载模型失败: '+e,'error'); }
}
async function onModelChange() {
    var modelName = document.getElementById('model-select').value;
    mediaItems = [];
    if (!modelName) { document.getElementById('model-info-box').classList.add('hidden'); return; }
    try {
        var info = await bridge.GetModelInfo(modelName);
        currentModel = info;
        var infoBox = document.getElementById('model-info-box');
        infoBox.classList.remove('hidden');
        var html = '<div><strong>'+info.name+'</strong></div><div>'+info.description+'</div>';
        if (info.help_link) html += '<div style="margin-top:4px"><a href="'+info.help_link+'" onclick="openLink(event,\''+info.help_link+'\')">📖 查看帮助文档</a></div>';
        infoBox.innerHTML = html;
        // Resolution
        var resSel = document.getElementById('param-resolution'); resSel.innerHTML = '';
        (info.resolutions||[]).forEach(function(r){ var o=document.createElement('option'); o.value=r; o.textContent=r; if(r===info.default_resolution) o.selected=true; resSel.appendChild(o); });
        // Ratio
        var ratioGroup = document.getElementById('param-ratio').closest('.form-group');
        if (info.ratio && info.ratio.visible) {
            ratioGroup.style.display = '';
            var ratioSel = document.getElementById('param-ratio'); ratioSel.innerHTML = '';
            (info.ratio.options||[]).forEach(function(r){ var o=document.createElement('option'); o.value=r; o.textContent=r; if(r===info.ratio.default) o.selected=true; ratioSel.appendChild(o); });
        } else {
            ratioGroup.style.display = 'none';
        }
        // Duration
        var dc = document.getElementById('duration-container');
        var dr = info.duration_range;
        if (dr.is_range) { 
            dc.innerHTML = '<input type="number" id="param-duration" min="'+dr.min+'" max="'+dr.max+'" step="'+dr.step+'" value="'+dr.min+'">'; 
            var durInput = document.getElementById('param-duration');
            durInput.addEventListener('change', function(){ 
                var v = parseInt(this.value);
                if(isNaN(v)) v = dr.min;
                if(v < dr.min) v = dr.min;
                if(v > dr.max) v = dr.max;
                this.value = v;
            });
            durInput.addEventListener('blur', function(){ 
                var v = parseInt(this.value);
                if(isNaN(v)) v = dr.min;
                if(v < dr.min) v = dr.min;
                if(v > dr.max) v = dr.max;
                this.value = v;
            });
        }
        else if (dr.discrete && dr.discrete.length>0) { var s='<select id="param-duration">'; dr.discrete.forEach(function(v){ s+='<option value="'+v+'">'+v+'秒</option>'; }); s+='</select>'; dc.innerHTML=s; }
        else { dc.innerHTML = '<input type="number" id="param-duration" value="'+dr.min+'">'; }
        // Watermark, Seed
        showHide('fg-watermark', info.has_watermark);
        var seedGroup = document.getElementById('param-seed').closest('.form-group');
        if(seedGroup) seedGroup.style.display = info.has_seed ? '' : 'none';
        // Audio setting
        if(info.audio_setting && info.audio_setting.visible){ showEl('fg-audio-setting'); var as=document.getElementById('param-audio-setting'); as.innerHTML=''; (info.audio_setting.options||['auto','origin']).forEach(function(o2){ var op=document.createElement('option'); op.value=o2; op.textContent=o2+(o2==='auto'?' (自动)':' (保留原声)'); if(o2===info.audio_setting.default)op.selected=true; as.appendChild(op); }); } else { hideEl('fg-audio-setting'); }
        // Prompt extend
        showHide('fg-prompt-extend', info.prompt_extend && info.prompt_extend.visible);
        if(info.prompt_extend) document.getElementById('param-prompt-extend').checked = info.prompt_extend.default==='true';
        // Audio
        if(info.audio && info.audio.visible){ showEl('fg-audio'); document.getElementById('param-audio').checked=info.audio.default==='true'; } else { hideEl('fg-audio'); }
        // Shot type
        if(info.shot_type && info.shot_type.visible){ showEl('fg-shot-type'); var st=document.getElementById('param-shot-type'); st.innerHTML=''; (info.shot_type.options||['single','multi']).forEach(function(o2){ var op=document.createElement('option'); op.value=o2; op.textContent=o2+(o2==='single'?' (单镜头)':' (多镜头)'); if(o2===info.shot_type.default)op.selected=true; st.appendChild(op); }); } else { hideEl('fg-shot-type'); }
        // Negative prompt
        if(info.negative_prompt && info.negative_prompt.visible){ showEl('fg-negative-prompt'); } else { hideEl('fg-negative-prompt'); document.getElementById('negative-prompt-input').value=''; }
        renderMediaArea();
    } catch(e) { showToast('获取模型信息失败: '+e,'error'); }
}
function showHide(elemId, vis) { var el=document.getElementById(elemId); if(!el)return; var g=el.closest('.form-group'); if(!g)return; if(vis){g.classList.remove('hidden');g.style.display='';}else{g.classList.add('hidden');g.style.display='none';}}
function showEl(id) { showHide(id, true); }
function hideEl(id) { showHide(id, false); }
function openLink(ev, url) { ev.preventDefault(); try{bridge.OpenVideoFile(url);}catch(e){} }
function renderMediaArea() { renderMediaList(); renderAddMediaButtons(); }
function renderMediaList() {
    var list = document.getElementById('media-list');
    if (mediaItems.length===0) { list.innerHTML='<div class="empty-state" style="padding:20px"><div class="icon">📎</div><p>暂无媒体数据</p></div>'; return; }
    var html='';
    mediaItems.forEach(function(item,idx){
        var name = item.filePath ? item.filePath.split('\\').pop() : '未知';
        var previewUrl = bridge.isDesktop ? ('file:///'+(item.filePath||'').replace(/\\/g,'/')) : (item.remoteURL || '');
        var prev = '';
        if(item.mediaCategory==='image') prev='<img src="'+previewUrl+'" onerror="this.parentElement.innerHTML=\'🖼️\'" style="width:100%;height:100%;object-fit:cover">';
        else if(item.mediaCategory==='video') prev='<video src="'+previewUrl+'" muted style="width:100%;height:100%;object-fit:cover"></video>';
        else prev='🎵';
        html+='<div class="media-item"><div class="media-preview">'+prev+'</div>';
        html+='<div class="media-info"><div class="name">'+name+'</div>';
        html+='<div class="meta">类型: '+(item.typeLabel||item.mediaType)+' | SHA256: '+(item.sha256||'').substring(0,16)+'...</div>';
        html+='<div class="meta">远程: '+(item.remoteURL||'未上传')+'</div></div>';
        html+='<div class="media-actions"><button class="btn btn-outline btn-sm" onclick="previewMedia('+idx+')">预览</button>';
        html+='<button class="btn btn-danger btn-sm" onclick="removeMedia('+idx+')">删除</button></div></div>';
    });
    list.innerHTML=html;
}
function renderAddMediaButtons() {
    if(!currentModel||!currentModel.media_types){document.getElementById('add-media-area').innerHTML='';return;}
    var html='';
    currentModel.media_types.forEach(function(mt){
        var cnt=mediaItems.filter(function(m){return m.mediaType===mt.type;}).length;
        if(cnt<mt.max_count) html+='<div class="add-media-btn" onclick="addMedia(\''+mt.type+'\')">'+(mt.required?'⭐ ':'')+'+ '+mt.label+' ('+mt.type+') '+cnt+'/'+mt.max_count+'</div>';
        else html+='<div class="add-media-btn" style="opacity:0.5;cursor:not-allowed">'+mt.label+' ✓ '+cnt+'/'+mt.max_count+'</div>';
    });
    document.getElementById('add-media-area').innerHTML=html;
}
async function addMedia(typeName) {
    if(!currentModel) return;
    var mt=currentModel.media_types.find(function(m){return m.type===typeName;});
    if(!mt) return;
    var cnt=mediaItems.filter(function(m){return m.mediaType===typeName;}).length;
    if(cnt>=mt.max_count){showToast('该类型媒体已达上限','warning');return;}
    var cat='file';
    if(mt.accept_types.startsWith('image'))cat='image';
    else if(mt.accept_types.startsWith('video'))cat='video';
    else if(mt.accept_types.startsWith('audio'))cat='audio';
    try{
        if(bridge.isDesktop){
            // Desktop mode: use Wails file dialog
            var fp=await bridge.OpenFileDialog(mt.label, mt.accept_types, mt.extensions||[]);
            if(!fp) return;
            showToast('正在计算SHA256...','info');
            var hash=await bridge.ComputeFileSHA256(fp);
            mediaItems.push({mediaType:typeName,typeLabel:mt.label,mediaCategory:cat,filePath:fp,sha256:hash,remoteURL:'',uploaded:false});
            renderMediaArea();
            showToast('文件已添加: '+fp.split(String.fromCharCode(92)).pop(),'success');
        } else {
            // Web mode: use HTML file input + upload
            var input=document.createElement('input');
            input.type='file';
            input.accept=mt.accept_types||'*';
            input.onchange=async function(){
                if(!input.files||!input.files[0]) return;
                var file=input.files[0];
                showToast('正在上传 '+file.name+'...','info');
                try{
                    var result=await bridge.uploadFile(file);
                    mediaItems.push({mediaType:typeName,typeLabel:mt.label,mediaCategory:cat,filePath:file.name,sha256:result.hash||'',remoteURL:result.url||'',uploaded:true});
                    renderMediaArea();
                    showToast('文件已上传: '+file.name,'success');
                }catch(e){showToast('上传失败: '+e,'error');}
            };
            input.click();
        }
    }catch(e){showToast('添加失败: '+e,'error');}
}
function removeMedia(idx){mediaItems.splice(idx,1);renderMediaArea();}
function previewMedia(idx){
    var item=mediaItems[idx];
    if(!item) return;
    if(bridge.isDesktop){
        if(!item.filePath) return;
        showPreview(item.filePath, item.mediaCategory);
    } else {
        var url = item.remoteURL || item.filePath;
        if(!url) return;
        showPreview(url, item.mediaCategory);
    }
}
async function submitVideoTask(){
    var model=document.getElementById('model-select').value;
    if(!model){showToast('请选择模型','warning');return;}
    var prompt=document.getElementById('prompt-input').value.trim();
    if(!prompt){showToast('请输入Prompt','warning');return;}
    // Validate required media
    if(currentModel&&currentModel.media_types){
        for(var i=0;i<currentModel.media_types.length;i++){
            var mt=currentModel.media_types[i];
            if(mt.required){
                var cnt=mediaItems.filter(function(m){return m.mediaType===mt.type;}).length;
                if(cnt===0){showToast('请添加必需的媒体: '+mt.label,'warning');return;}
            }
        }
    }
    // Upload media (only needed for desktop mode, web mode uploads on add)
    if(bridge.isDesktop){
        for(var i=0;i<mediaItems.length;i++){
            var item=mediaItems[i];
            if(!item.uploaded){
                showToast('正在上传 '+item.typeLabel+'...','info');
                try{
                    var result=await bridge.UploadFileToMinIO(item.filePath,item.sha256);
                    item.remoteURL=result.url;item.uploaded=true;
                }catch(e){showToast('上传失败: '+e,'error');return;}
            }
        }
    }
    // Build params
    var params={resolution:document.getElementById('param-resolution').value};
    var ratioEl=document.getElementById('param-ratio');if(ratioEl&&ratioEl.closest('.form-group').style.display!=='none')params.ratio=ratioEl.value;
    var durEl=document.getElementById('param-duration');
    if(durEl){
        var durVal=parseInt(durEl.value);
        if(durEl.tagName==='SELECT'){
            params.duration=durVal;
        }else{
            var durMin=parseInt(durEl.min)||0,durMax=parseInt(durEl.max)||999;
            if(isNaN(durVal)||durVal<durMin)durVal=durMin;
            if(durVal>durMax)durVal=durMax;
            durEl.value=durVal;
            params.duration=durVal;
        }
    }
    var wmEl=document.getElementById('param-watermark');if(wmEl&&wmEl.closest('.form-group').style.display!=='none')params.watermark=wmEl.checked;
    var seedEl=document.getElementById('param-seed');if(seedEl&&seedEl.value!==''&&seedEl.closest('.form-group').style.display!=='none')params.seed=parseInt(seedEl.value);
    var asEl=document.getElementById('param-audio-setting');if(asEl&&asEl.closest('.form-group').style.display!=='none')params.audio_setting=asEl.value;
    var peEl=document.getElementById('param-prompt-extend');if(peEl&&peEl.closest('.form-group').style.display!=='none')params.prompt_extend=peEl.checked;
    var audioEl=document.getElementById('param-audio');if(audioEl&&audioEl.closest('.form-group').style.display!=='none')params.audio=audioEl.checked;
    var stEl=document.getElementById('param-shot-type');if(stEl&&stEl.closest('.form-group').style.display!=='none')params.shot_type=stEl.value;
    var npEl=document.getElementById('negative-prompt-input');if(npEl&&npEl.value.trim()!==''&&npEl.closest('.form-group').style.display!=='none')params.negative_prompt=npEl.value.trim();
    var reqData={model:model,prompt:prompt,media:mediaItems.map(function(m){return{local_path:m.filePath,remote_url:m.remoteURL,media_type:m.mediaType,sha256:m.sha256};}),parameters:params};
    try{
        showToast('正在提交任务...','info');
        var task=await bridge.SubmitVideoTask(JSON.stringify(reqData));
        showToast('任务已提交! TaskID: '+task.task_id,'success');
        document.getElementById('prompt-input').value='';mediaItems=[];renderMediaArea();
        switchPage('tasks');loadTaskList();
    }catch(e){showToast('提交失败: '+e,'error');}
}
// Tasks Page
var currentDetailTaskId = null;
function initTasksPage() {
    var page=document.getElementById('page-tasks');
    page.innerHTML='<h2 style="margin-bottom:20px">📋 任务列表</h2>'
    +'<div id="task-list-view"><div id="task-list-container" class="task-list"></div></div>'
    +'<div id="task-detail-view" class="hidden"><div style="margin-bottom:16px"><button class="btn btn-outline" onclick="backToList()">← 返回列表</button></div>'
    +'<div id="task-detail-container"></div></div>';
    loadTaskList();
}
async function loadTaskList() {
    try{
        var tasks=await bridge.GetTaskList();
        var c=document.getElementById('task-list-container');
        if(!tasks||tasks.length===0){c.innerHTML='<div class="empty-state"><div class="icon">📋</div><p>暂无任务记录</p></div>';return;}
        var html='';
        tasks.forEach(function(t){
            var p=t.prompt||'';var dp=p.length>60?p.substring(0,60)+'...':p;
            html+='<div class="task-item" onclick="showTaskDetail(\''+t.id+'\')">';
            html+='<div class="task-model">'+t.model+'</div>';
            html+='<div class="task-prompt">'+dp+'</div>';
            html+='<div>'+statusBadge(t.status)+'</div>';
            html+='<div class="task-time">'+formatTime(t.created_at)+'</div></div>';
        });
        c.innerHTML=html;
    }catch(e){showToast('加载失败: '+e,'error');}
}
async function showTaskDetail(taskId) {
    currentDetailTaskId = taskId;
    try{
        var t=await bridge.GetTaskDetail(taskId);
        if(!t){showToast('任务不存在','error');return;}
        document.getElementById('task-list-view').classList.add('hidden');
        document.getElementById('task-detail-view').classList.remove('hidden');
        var c=document.getElementById('task-detail-container');
        var h='<div class="task-detail"><div class="detail-header"><h3>任务详情</h3>'+statusBadge(t.status)+'</div>';
        h+='<div class="detail-grid">';
        h+='<dt>任务ID</dt><dd>'+(t.task_id||t.id)+'</dd>';
        h+='<dt>模型</dt><dd>'+t.model+'</dd>';
        h+='<dt>状态</dt><dd>'+t.status+(t.progress?' ('+t.progress+')':'')+'</dd>';
        h+='<dt>创建时间</dt><dd>'+formatTime(t.created_at)+'</dd>';
        h+='<dt>更新时间</dt><dd>'+formatTime(t.updated_at)+'</dd>';
        h+='<dt>Prompt</dt><dd>'+(t.prompt||'-')+'</dd>';
        h+='<dt>请求URL</dt><dd>'+(t.request_url||'-')+'</dd>';
        h+='<dt>失败原因</dt><dd>'+(t.fail_reason||'-')+'</dd>';
        h+='<dt>结果URL</dt><dd>'+(t.result_url?'<a href="#" onclick="openLink(event,\''+t.result_url+'\')">'+t.result_url+'</a>':'-')+'</dd></div>';
        if(t.parameters){h+='<div class="card-title mt-16">⚙️ 参数</div><pre class="poll-log">'+JSON.stringify(t.parameters,null,2)+'</pre>';}
        if(t.media&&t.media.length>0){
            h+='<div class="card-title mt-16">📎 媒体</div><div class="detail-grid">';
            t.media.forEach(function(m,i){h+='<dt>媒体#'+(i+1)+'</dt><dd>类型:'+m.media_type+'<br>本地:'+m.local_path+'<br>远程:'+m.remote_url+'<br>SHA256:'+m.sha256+'</dd>';});
            h+='</div>';
        }
        if(t.post_data){h+='<div class="card-title mt-16">📤 提交数据</div>';try{h+='<pre class="poll-log">'+JSON.stringify(JSON.parse(t.post_data),null,2)+'</pre>';}catch(e){h+='<pre class="poll-log">'+t.post_data+'</pre>';}}
        if(t.submit_response){h+='<div class="card-title mt-16">📥 提交响应</div>';try{h+='<pre class="poll-log">'+JSON.stringify(JSON.parse(t.submit_response),null,2)+'</pre>';}catch(e){h+='<pre class="poll-log">'+t.submit_response+'</pre>';}}
        if(t.local_video){h+='<div class="card-title mt-16">视频预览</div><div class="video-preview-container" id="video-preview-area"></div><button class="btn btn-primary mt-8" data-path="' + t.local_video + '" onclick="loadInlineVideo(this.getAttribute(\'data-path\'))">加载视频预览</button>';}
        if(t.usage){
            h+='<div class="card-title mt-16">📊 使用统计</div><div class="usage-stats">';
            if(t.usage.SR)h+='<div class="usage-stat"><div class="value">'+t.usage.SR+'</div><div class="label">分辨率</div></div>';
            if(t.usage.duration)h+='<div class="usage-stat"><div class="value">'+t.usage.duration+'</div><div class="label">总时长</div></div>';
            if(t.usage.input_video_duration)h+='<div class="usage-stat"><div class="value">'+t.usage.input_video_duration+'</div><div class="label">输入时长</div></div>';
            if(t.usage.output_video_duration)h+='<div class="usage-stat"><div class="value">'+t.usage.output_video_duration+'</div><div class="label">输出时长</div></div>';
            if(t.usage.video_count)h+='<div class="usage-stat"><div class="value">'+t.usage.video_count+'</div><div class="label">视频数</div></div>';
            h+='</div>';
        }
        if(t.poll_logs&&t.poll_logs.length>0){
            h+='<div class="card-title mt-16">📝 轮询日志 ('+t.poll_logs.length+'条)</div><div class="poll-log">';
            t.poll_logs.forEach(function(log){
                h+='<span style="color:#94a3b8">['+formatTime(log.timestamp)+']</span> ';
                if(log.error)h+='<span style="color:#f87171">ERROR: '+log.error+'</span>\n';
                else{try{var p=JSON.parse(log.body);var st=p.data?p.data.status:'';var pr=p.data?p.data.progress:'';h+='<span style="color:'+(st==='SUCCESS'?'#34d399':'#fbbf24')+'">状态:'+st+' 进度:'+pr+'</span>\n';}catch(e){h+=log.body.substring(0,200)+'\n';}}
            });
            h+='</div>';
        }
        h+='</div>';
        c.innerHTML=h;
    }catch(e){showToast('加载详情失败: '+e,'error');}
}
function backToList(){currentDetailTaskId=null;document.getElementById('task-list-view').classList.remove('hidden');document.getElementById('task-detail-view').classList.add('hidden');loadTaskList();}
// Preview Modal
async function showPreview(filePath, category) {
    var modal = document.getElementById("preview-modal");
    var titleEl = document.getElementById("preview-title");
    var body = document.getElementById("preview-content");
    var parts = filePath.replace(/\\/g, "/").split("/");
    var fileName = parts[parts.length - 1];
    titleEl.textContent = fileName;
    var isUrl = filePath.startsWith("http://") || filePath.startsWith("https://");
    body.innerHTML = '<div class="preview-loading">加载中...</div>';
    modal.classList.remove("hidden");
    try {
        if (category === "video" || category === "audio") {
            var fileUrl = isUrl ? filePath : await bridge.GetFilePreviewURL(filePath);
            if (!fileUrl) throw new Error("无法获取文件URL");
            if (category === "video") {
                body.innerHTML = '<video controls autoplay style="max-width:100%;max-height:75vh" src="' + fileUrl + '"></video>';
            } else {
                body.innerHTML = '<div style="text-align:center;padding:20px"><div style="font-size:48px;margin-bottom:16px">🎵</div><div>' + fileName + '</div></div><audio controls autoplay src="' + fileUrl + '"></audio>';
            }
        } else if (category === "image") {
            var imgSrc = isUrl ? filePath : await bridge.GetFileAsDataURL(filePath);
            body.innerHTML = '<img src="' + imgSrc + '">';
        } else {
            body.innerHTML = '<div style="text-align:center;padding:40px"><div style="font-size:48px">📄</div><div>' + fileName + '</div></div>';
        }
    } catch(e) {
        body.innerHTML = '<div style="text-align:center;padding:40px"><div style="font-size:48px">❌</div><div>加载失败: ' + e.message + '</div></div>';
    }
}

async function loadInlineVideo(filePath) {
    var container = document.getElementById("video-preview-area");
    if (!container) return;
    container.innerHTML = '<div class="preview-loading">加载中...</div>';
    try {
        var isUrl = filePath.indexOf('http://') === 0 || filePath.indexOf('https://') === 0;
        var fileUrl = isUrl ? filePath : await bridge.GetFilePreviewURL(filePath);
        if (!fileUrl) throw new Error("无法获取文件URL");
        container.innerHTML = '<video controls style="width:100%;max-width:640px;border-radius:8px;background:#000" src="' + fileUrl + '"></video>';
    } catch(e) {
        container.innerHTML = '<div style="text-align:center;padding:20px;color:#f87171">加载失败: ' + e.message + '</div>';
    }
}
function closePreview(e) {
    if (e.target === e.currentTarget) closePreviewForce();
}
function closePreviewForce() {
    var modal = document.getElementById("preview-modal");
    var body = document.getElementById("preview-content");
    if(body) body.innerHTML = "";
    if(modal) modal.classList.add("hidden");
}
document.addEventListener("keydown", function(e) {
    if (e.key === "Escape") closePreviewForce();
});

// Navigation
function switchPage(name){
    document.querySelectorAll('.nav-item').forEach(function(i){i.classList.toggle('active',i.dataset.page===name);});
    document.querySelectorAll('.page').forEach(function(p){p.classList.toggle('active',p.id==='page-'+name);});
}
// Init
document.addEventListener('DOMContentLoaded',function(){
    document.querySelectorAll('.nav-item').forEach(function(item){
        item.addEventListener('click',function(){
            var p=item.dataset.page;switchPage(p);
            if(p==='settings')loadSettings();
            if(p==='tasks')loadTaskList();
        });
    });
    initSettingsPage();initCreatePage();initTasksPage();
    if(window.runtime){
        // Desktop mode: Wails runtime events
        window.runtime.EventsOn('task:updated',function(data){
            try{
                var t=JSON.parse(data);
                showToast('任务状态更新: '+t.status,t.status==='success'?'success':'info');
                loadTaskList();
                if(currentDetailTaskId && t.id===currentDetailTaskId){showTaskDetail(currentDetailTaskId);}
            }catch(e){}
        });
        window.runtime.EventsOn('task:success',function(){showToast('🎉 视频生成完成!','success');});
        window.runtime.EventsOn('task:failed',function(data){
            try{var t=JSON.parse(data);showToast('❌ 任务失败: '+(t.fail_reason||'未知'),'error');}catch(e){showToast('❌ 任务失败','error');}
        });
    } else {
        // Web mode: WebSocket task events via adapter
        bridge.onTaskUpdate(function(data){
            try{
                var t=JSON.parse(data);
                showToast('任务状态更新: '+t.status,t.status==='success'?'success':'info');
                loadTaskList();
                if(currentDetailTaskId && t.id===currentDetailTaskId){showTaskDetail(currentDetailTaskId);}
                if(t.status==='success'){showToast('🎉 视频生成完成!','success');}
                if(t.status==='failed'){showToast('❌ 任务失败: '+(t.fail_reason||'未知'),'error');}
            }catch(e){}
        });
    }
});