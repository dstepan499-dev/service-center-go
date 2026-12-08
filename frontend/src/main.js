import './style.css';
import Chart from 'chart.js/auto';
import * as API from '../wailsjs/go/main/App.js';
import {WindowSetTitle} from '../wailsjs/runtime/runtime.js';
import {currentLanguage, locale, setLanguage, t, translateMarkup, translateMessage} from './i18n.js';

const $ = (id) => document.getElementById(id);
const escapeHTML = (value) => String(value ?? '').replace(/[&<>"']/g, (c) => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const money = (value) => new Intl.NumberFormat(locale(), {style:'currency', currency:'RUB', maximumFractionDigits:2}).format(Number(value || 0));
const localDate = (date = new Date()) => `${date.getFullYear()}-${String(date.getMonth()+1).padStart(2,'0')}-${String(date.getDate()).padStart(2,'0')}`;
const show = (element, visible) => { element.hidden = !visible; element.classList.toggle('hidden', !visible); };
const statusNames = {diagnostics:'Диагностика', repair:'Ремонт', ready:'Готов', issued:'Выдан'};
const orderNumberPattern = /^ORD-[0-9]+(-[0-9]+)?$/;
const roleNames = {director:'Директор', admin:'Администратор', manager:'Менеджер', master:'Мастер', warehouse:'Кладовщик'};
const sections = {
 orders:['Заказы на ремонт','Приём, диагностика и движение заказов'],
 clients:['Клиенты','Физические лица и организации'],
 items:['Техника','Оборудование, принятое в сервис'],
 parts:['Склад запчастей','Комплектующие, остатки и поставщики'],
 suppliers:['Поставщики','Контакты партнёров сервисного центра'],
 documents:['Документы','SQL-отчёты и экспорт данных'],
 analytics:['Аналитика','Показатели работы сервисного центра'],
 help:['Руководство пользователя'],
};
const directorySections = ['clients', 'items', 'suppliers'];
const permissions = {
 director:Object.keys(sections), admin:Object.keys(sections),
 manager:['orders','clients','items','help'], master:['orders','parts','help'], warehouse:['parts','suppliers','help'],
};
const state = {user:null, tab:null, orders:[], parts:[], directory:null, report:null, reportPreset:-1, charts:{}, dashboard:null, analyticsUpdatedAt:null, generation:0};
const sortState = {orders:{key:'id',asc:false}, parts:{key:'name',asc:true}, directory:{key:0,asc:true}, report:{key:0,asc:true}};
let toastTimer;
const messages = new Map();
function setMessage(id, message) {
 messages.set(id, message);
 $(id).textContent = translateMessage(message);
}
function toast(message, error = false) {
 setMessage('toast', message); $('toast').classList.toggle('error-toast',error); show($('toast'),true);
 clearTimeout(toastTimer); toastTimer=setTimeout(()=>show($('toast'),false),error?8000:4000);
}
function errorText(id, message) { setMessage(id, message); show($(id),Boolean(message)); }
async function busy(button, action) { if(button?.disabled)return; if(button)button.disabled=true; try{return await action();}finally{if(button)button.disabled=false;} }
function bind(id, action) { $(id).addEventListener('click', (event)=>{Promise.resolve().then(()=>action(event)).catch((error)=>toast(error,true));}); }
function requireSuccess(response) { if(!response?.success)throw new Error(response?.message || 'Операция не выполнена'); return response; }
function isAdmin() { return ['director','admin'].includes(state.user?.role); }
function canManageParts() { return ['director','admin','warehouse'].includes(state.user?.role); }

const modalFocusSelector = 'button:not(:disabled),input:not(:disabled),select:not(:disabled),textarea:not(:disabled),[tabindex="0"]';
let lastFocus, modalBusy=false;
function openModal(title, html) {
 lastFocus=document.activeElement; $('modal-title').textContent=t(title); $('modal-body').innerHTML=html;
 show($('modal-root'),true); $('main-screen').inert=true; requestAnimationFrame(()=>$('modal-body').querySelector(modalFocusSelector)?.focus());
 $('modal-body').querySelectorAll('[data-close]').forEach((button)=>button.addEventListener('click',closeModal));
}
function closeModal() { if(modalBusy)return; show($('modal-root'),false); $('main-screen').inert=false; $('modal-body').replaceChildren(); lastFocus?.focus(); }
bind('close-modal',closeModal);
$('modal-root').addEventListener('click',(event)=>{if(event.target===$('modal-root'))closeModal();});
document.addEventListener('keydown',(event)=>{
 if($('modal-root').hidden)return;
 if(event.key==='Escape'){event.preventDefault();closeModal();}
 if(event.key==='Tab'){
  const items=[...$('modal-root').querySelectorAll(modalFocusSelector)].filter(el=>el.getClientRects().length);
  if(!items.length){event.preventDefault();return;}
  const first=items[0],last=items.at(-1);
  if(event.shiftKey && document.activeElement===first){event.preventDefault();last.focus();}
  else if(!event.shiftKey && document.activeElement===last){event.preventDefault();first.focus();}
 }
});
$('view-help').addEventListener('click', event => {
 const shot = event.target.closest('.guide-shot');
 if (!shot) return;
 const image = shot.querySelector('img');
 const crop = shot.dataset.guideCrop;
 const frame = crop ? ` data-guide-crop="${escapeHTML(crop)}"` : '';
 openModal(image.alt, `<div class="guide-preview" tabindex="0"><div class="guide-shot guide-shot-original"${frame}><img src="${escapeHTML(image.currentSrc || image.src)}" alt="${escapeHTML(image.alt)}"></div></div>`);
});

function formActions(label='Сохранить') { return `<div id="form-error" class="error hidden" role="alert"></div><div class="form-actions"><button type="button" data-close>${t("Отмена")}</button><button type="submit" class="primary">${t(label)}</button></div>`; }
function bindModalForm(action) {
 $('modal-form').addEventListener('submit',async(event)=>{
  event.preventDefault();const form=event.currentTarget;if(!form.reportValidity())return;
  const button=form.querySelector('button[type=submit]');errorText('form-error','');
  await busy(button,async()=>{modalBusy=true;try{const response=requireSuccess(await action(form));modalBusy=false;closeModal();toast(response.message);}catch(error){errorText('form-error',error.message||error);}finally{modalBusy=false;}});
 });
}

$('login-form').addEventListener('submit',async(event)=>{
 event.preventDefault();errorText('auth-error','');
 const username=$('username').value.trim(), password=$('password').value;
 if(!username||!password.trim()){errorText('auth-error','Заполните поля логина и пароля');return;}
 await busy($('btn-login'),async()=>{
  try{
   const response=await API.Login(username,password);if(!response.success||!response.user)throw new Error(response.message);
   state.user=response.user;state.generation++;$('password').value='';
   $('user-name').textContent=state.user.fullName;$('user-role').textContent=t(roleNames[state.user.role]||state.user.role);
   const allowed=permissions[state.user.role]||[];
   configureNavigation(allowed);
   show($('auth-screen'),false);show($('main-screen'),true);show($('add-order'),state.user.role!=='master');show($('add-part'),canManageParts());
   await navigate(allowed[0]);
  }catch(error){errorText('auth-error',error.message||error);}
 });
});
bind('btn-logout',async()=>{
 await API.Logout();state.generation++;state.user=null;state.orders=[];state.parts=[];state.directory=null;state.report=null;state.reportPreset=-1;state.dashboard=null;state.analyticsUpdatedAt=null;
 $('navigation').querySelectorAll('.nav-group[open]').forEach(group => { group.open = false; });
 Object.values(state.charts).forEach(chart=>chart.destroy());state.charts={};modalBusy=false;closeModal();
 document.querySelectorAll('.view').forEach(el=>show(el,false));
 ['orders-table','parts-table'].forEach(id=>$(id).innerHTML='<thead></thead><tbody></tbody>');
 ['directory-table','report-table','kpi-grid','orders-summary'].forEach(id=>$(id).replaceChildren());
 ['order-search','part-search','directory-search'].forEach(id=>$(id).value='');$('export-csv').disabled=true;
 errorText('sql-error', '');
 errorText('analytics-error', '');
 $('result-count').textContent = t('Запрос ещё не выполнен');
 $('analytics-updated').textContent = '';
 show($('main-screen'),false);show($('auth-screen'),true);$('username').focus();
});
function configureNavigation(allowed) {
 $('navigation').querySelectorAll('[data-tab]').forEach(button => {
  const key = button.dataset.tab;
  button.textContent = sectionTitle(key);
  show(button, allowed.includes(key));
 });
 show($('directories-menu'), directorySections.some(key => allowed.includes(key)));
}

function closeNavigationGroup(group) {
 group.open = false;
 group.querySelector('summary').focus();
}

$('navigation').addEventListener('click', event => {
 const button = event.target.closest('button');
 if (!button) return;
 const group = button.closest('.nav-group');
 if (group) closeNavigationGroup(group);
 if (button.dataset.tab) navigate(button.dataset.tab).catch(error => toast(error, true));
}, {capture: true});

document.addEventListener('click', event => {
 $('navigation').querySelectorAll('.nav-group[open]').forEach(group => {
  if (!group.contains(event.target)) group.open = false;
 });
});

$('navigation').addEventListener('keydown', event => {
 if (event.key !== 'Escape') return;
 const group = $('navigation').querySelector('.nav-group[open]');
 if (!group) return;
 event.preventDefault();
 closeNavigationGroup(group);
});

function sectionTitle(key) {
 return t(key === 'orders' && state.user.role === 'master' ? 'Мои заказы' : sections[key][0]);
}

function renderPageHeading(key) {
 $('page-title').textContent = sectionTitle(key);
 const description = sections[key][1];
 $('page-description').textContent = t(description);
 show($('page-description'), Boolean(description));
}

async function navigate(key) {
 if(!permissions[state.user?.role]?.includes(key))return;
 if (state.tab !== key && directorySections.includes(key)) {
  $('directory-search').value = '';
  sortState.directory = {key: 0, asc: true};
 }
 state.tab=key;document.querySelectorAll('.view').forEach(el=>show(el,false));
 $('navigation').querySelectorAll('[data-tab]').forEach(button => {
  button.setAttribute('aria-current', button.dataset.tab === key ? 'page' : 'false');
 });
 renderPageHeading(key);
 const view=directorySections.includes(key)?'directory':key;show($(`view-${view}`),true);
 if(key==='orders')await loadOrders();else if(key==='parts')await loadParts();else if(view==='directory')await loadDirectory();else if(key==='analytics')await loadAnalytics();
}

const orderColumns=[['orderNumber','№ заказа'],['itemName','Техника'],['clientName','Клиент'],['masterName','Мастер'],['acceptanceDate','Принят'],['totalCost','Сумма'],['status','Статус']];
const partColumns=[['article','Артикул'],['name','Наименование'],['stockQuantity','Остаток'],['purchasePrice','Закупочная'],['retailPrice','Розничная'],['supplierName','Поставщик']];
function sorted(rows, kind) {
 const {key,asc}=sortState[kind];return [...rows].sort((a,b)=>{const x=a[key],y=b[key];const order=typeof x==='number'&&typeof y==='number'?x-y:String(x??'').localeCompare(String(y??''),locale(),{numeric:true});return asc?order:-order;});
}
function tableHeader(columns,kind,actions=false) { const sort=sortState[kind];return `<tr>${columns.map(([key,label])=>`<th data-sort="${key}" tabindex="0" aria-sort="${sort.key===key?(sort.asc?'ascending':'descending'):'none'}">${escapeHTML(kind === 'report' ? label : t(label))} <span>${sort.key===key?(sort.asc?'▲':'▼'):'↕'}</span></th>`).join('')}${actions?`<th>${t("Действия")}</th>`:''}</tr>`; }
function emptyRow(count,text) { return `<tr><td class="empty" colspan="${count}">${escapeHTML(t(text))}</td></tr>`; }
function bindSort(id,kind,render) {
 const sort=(event)=>{const th=event.target.closest('[data-sort]');if(!th)return;let key=th.dataset.sort;if(kind==='directory'||kind==='report')key=Number(key);const s=sortState[kind];s.asc=s.key===key?!s.asc:true;s.key=key;render();};
 $(id).addEventListener('click',sort);$(id).addEventListener('keydown',event=>{if(['Enter',' '].includes(event.key)&&event.target.matches('th[data-sort]')){event.preventDefault();sort(event);}});
}
async function loadOrders() {
 const generation=state.generation;$('orders-table').querySelector('tbody').innerHTML=emptyRow(8,'Загрузка заказов…');
 try{const rows=await API.GetOrders();if(generation!==state.generation)return;state.orders=rows||[];renderOrders();}
 catch(error){$('orders-table').querySelector('tbody').innerHTML=emptyRow(8,t('Ошибка: {message}', {message: translateMessage(error)}));}
}
function renderOrders() {
 const term=$('order-search').value.trim().toLocaleLowerCase(locale());
 const rows=sorted(state.orders.filter(row=>[row.orderNumber,row.itemName,row.clientName,row.masterName,t(statusNames[row.status])].some(v=>String(v||'').toLocaleLowerCase(locale()).includes(term))),'orders');
 $('orders-table').querySelector('thead').innerHTML=tableHeader(orderColumns,'orders',true);
 $('orders-table').querySelector('tbody').innerHTML=rows.length?rows.map(o=>`<tr><td><strong>${escapeHTML(o.orderNumber)}</strong></td><td>${escapeHTML(o.itemName)}</td><td>${escapeHTML(o.clientName)}</td><td>${escapeHTML(o.masterName)}</td><td>${escapeHTML(o.acceptanceDate)}</td><td>${money(o.totalCost)}</td><td><span class="badge badge-${escapeHTML(o.status)}">${escapeHTML(t(statusNames[o.status] || o.status))}</span></td><td><div class="actions"><button data-order-action="details" data-id="${o.id}">${t("Состав")}</button>${o.status!=='issued'?`<button data-order-action="edit" data-id="${o.id}">${t("Изменить")}</button>${isAdmin()?`<button class="quiet-danger" data-order-action="delete" data-id="${o.id}">${t("Удалить")}</button>`:''}`:''}</div></td></tr>`).join(''):emptyRow(8,'Заказов не найдено');
 $('orders-summary').innerHTML=`<span><strong>${rows.length}</strong> ${t('найдено')}</span><span><strong>${state.orders.filter(o=>['diagnostics','repair'].includes(o.status)).length}</strong> ${t('в работе')}</span><span><strong>${state.orders.filter(o=>o.status==='ready').length}</strong> ${t('готовы к выдаче')}</span>`;
}
async function loadParts() {
 const generation=state.generation;$('parts-table').querySelector('tbody').innerHTML=emptyRow(7,'Загрузка склада…');
 try{const rows=await API.GetSpareParts();if(generation!==state.generation)return;state.parts=rows||[];renderParts();}catch(error){$('parts-table').querySelector('tbody').innerHTML=emptyRow(7,t('Ошибка: {message}', {message: translateMessage(error)}));}
}
function renderParts() {
 const term=$('part-search').value.trim().toLocaleLowerCase(locale());const rows=sorted(state.parts.filter(p=>[p.article,p.name,p.supplierName].some(v=>String(v||'').toLocaleLowerCase(locale()).includes(term))),'parts');
 $('parts-table').querySelector('thead').innerHTML=tableHeader(partColumns,'parts',true);
 $('parts-table').querySelector('tbody').innerHTML=rows.length?rows.map(p=>`<tr><td><code>${escapeHTML(p.article)}</code></td><td><strong>${escapeHTML(p.name)}</strong></td><td class="${p.stockQuantity<=5?'stock-low':''}">${p.stockQuantity} ${t('шт.')}</td><td>${money(p.purchasePrice)}</td><td>${money(p.retailPrice)}</td><td>${escapeHTML(p.supplierName)}</td><td><div class="actions">${canManageParts()?`<button data-part-action="edit" data-id="${p.id}">${t("Изменить")}</button><button class="quiet-danger" data-part-action="delete" data-id="${p.id}">${t("Удалить")}</button>`:`<span class="muted">${t("Просмотр")}</span>`}</div></td></tr>`).join(''):emptyRow(7,'Запчастей не найдено');
}
bindSort('orders-table','orders',renderOrders);bindSort('parts-table','parts',renderParts);
$('order-search').addEventListener('input',renderOrders);$('part-search').addEventListener('input',renderParts);
bind('refresh-orders',()=>busy($('refresh-orders'),loadOrders));bind('refresh-parts',()=>busy($('refresh-parts'),loadParts));

function options(list, selected, type=false) { return (list||[]).map(item=>{const value=type?`${item.type}:${item.id}`:String(item.id);return `<option value="${escapeHTML(value)}" ${String(selected)===value?'selected':''}>${escapeHTML(item.name)}</option>`;}).join(''); }
function field(label, id, value = '', type = 'text', extra = '') {
 const attributes = extra.replace(/title="([^"]+)"/g, (_, title) => `title="${escapeHTML(t(title))}"`);
 return `<label>${t(label)}<input id="${id}" type="${type}" value="${escapeHTML(value)}" ${attributes}></label>`;
}
async function editOrder(order=null) {
 const generation=state.generation;
 const [items,clients,masters,faults,parts,detail]=await Promise.all([API.GetItemsLookup(),API.GetClientsLookup(),API.GetMastersLookup(),API.GetFaultsLookup(),API.GetPartsLookup(),order?API.GetOrderComposition(order.id):Promise.resolve({faultIds:[],partItems:[]})]);
 if(generation!==state.generation)return;
 const d=order||{orderNumber:`ORD-${Date.now()}`,acceptanceDate:localDate(),warrantyMonths:6,totalCost:1500,status:'diagnostics',quality:'success',clientType:'individual'};
 const technician=state.user.role==='master',locked=technician?'disabled':'';
 const dateBounds = `min="0001-01-01" max="${localDate()}"`;
 openModal(order ? t('Заказ {number}', {number: order.orderNumber}) : 'Новый заказ',`<form id="modal-form"><div class="form-grid">${field('Номер заказа *','f-number',d.orderNumber,'text',`required maxlength="30" ${locked}`)}${field('Дата приёма *','f-date',d.acceptanceDate,'date',`required ${dateBounds} ${locked}`)}<label>${t("Техника *")}<select id="f-item" required ${locked}><option value="">${t("Выберите значение")}</option>${options(items,d.itemId)}</select></label><label>${t("Клиент *")}<select id="f-client" required ${locked}><option value="">${t("Выберите значение")}</option>${options(clients,`${d.clientType}:${d.clientId}`,true)}</select><small>${t("Физические лица и организации")}</small></label><label>${t("Мастер *")}<select id="f-master" required ${locked}><option value="">${t("Выберите значение")}</option>${options(masters,d.masterId)}</select></label>${field('Гарантия, месяцев *','f-warranty',d.warrantyMonths,'number',`required min="1" max="120" step="1" ${locked}`)}${field('Стоимость, ₽ *','f-cost',d.totalCost,'number',`required min="0" max="9999999999.99" step="0.01" ${locked}`)}<label>${t("Статус *")}<select id="f-status">${Object.entries(statusNames).filter(([key])=>!technician||key!=='issued').map(([key,label])=>`<option value="${key}" ${d.status===key?'selected':''}>${t(label)}</option>`).join('')}</select></label>${field('Дата выдачи','f-issue',d.issueDate||'','date',dateBounds)}<label>${t("Качество")}<select id="f-quality"><option value="success">${t("Без гарантийного брака")}</option><option value="warranty_defect" ${d.quality==='warranty_defect'?'selected':''}>${t("Гарантийный брак")}</option></select></label><div class="form-divider span-2">${t("ДЕФЕКТОВКА И КОМПЛЕКТУЮЩИЕ")}</div><label class="span-2">${t("Выявленные дефекты")}<select id="f-faults" multiple>${options(faults)}</select><small>${t("Удерживайте Ctrl для выбора нескольких дефектов.")}</small></label><div class="span-2"><label>${t("Используемые запчасти")}</label><div id="order-part-rows"></div><button type="button" id="append-part" style="margin-top:12px">${t("＋ Добавить запчасть")}</button><p class="table-note">${t("Списание произойдёт при выдаче. До выдачи детали не резервируются.")}</p></div></div>${formActions('Сохранить заказ')}</form>`);
 const availableParts=[...(parts||[])];for(const p of detail.partItems||[]){if(!availableParts.some(x=>x.id===p.partId))availableParts.push({id:p.partId,name:t('Деталь №{id} (остаток 0)', {id: p.partId})});}
 const orderNumber = $('f-number');
 const validateNumber = () => {
  const value = orderNumber.value.trim();
  const valid = value && (value === order?.orderNumber || orderNumberPattern.test(value));
  orderNumber.setCustomValidity(valid ? '' : t('введите номер заказа в формате ORD-123 или ORD-2026-001, до 30 символов'));
 };
 orderNumber.addEventListener('input', validateNumber);
 validateNumber();
 const status = $('f-status');
 const acceptanceDate = $('f-date');
 const issueDate = $('f-issue');
 const updateIssueDate = () => {
  issueDate.disabled = technician || status.value !== 'issued';
  issueDate.min = acceptanceDate.value || '0001-01-01';
 };
 status.addEventListener('change', updateIssueDate);
 acceptanceDate.addEventListener('input', updateIssueDate);
 updateIssueDate();
 for(const option of $('f-faults').options)option.selected=(detail.faultIds||[]).includes(Number(option.value));
 const addRow=(part={})=>{
  const row=document.createElement('div');row.className='part-row';row.innerHTML=`<select aria-label="${t("Запчасть")}" required><option value="">${t("Выберите деталь")}</option>${options(availableParts,part.partId)}</select><input aria-label="${t("Количество")}" type="number" min="1" step="1" max="2147483647" required value="${part.quantity||1}"><button type="button" aria-label="${t("Удалить запчасть")}">✕</button>`;
  row.querySelector('button').addEventListener('click',()=>row.remove());$('order-part-rows').append(row);
 };
 (detail.partItems||[]).forEach(addRow);$('append-part').addEventListener('click',()=>addRow());
 bindModalForm(async()=>{
  const [clientType,clientId]=$('f-client').value.split(':');
  const dto={id:order?.id||0,orderNumber:$('f-number').value.trim(),itemId:Number($('f-item').value),clientType,clientId:Number(clientId),masterId:Number($('f-master').value),acceptanceDate:$('f-date').value,warrantyMonths:Number($('f-warranty').value),totalCost:Number($('f-cost').value),status:$('f-status').value,quality:$('f-quality').value,issueDate:issueDate.disabled?null:issueDate.value||null,faultIds:[...$('f-faults').selectedOptions].map(o=>Number(o.value)),parts:[...$('order-part-rows').children].map(row=>({partId:Number(row.querySelector('select').value),quantity:Number(row.querySelector('input').value)}))};
  if(new Set(dto.parts.map(p=>p.partId)).size!==dto.parts.length)throw new Error('Объедините одинаковые запчасти в одну строку');
  const response=await (order?API.UpdateOrder(dto):API.CreateOrder(dto));if(response.success)await loadOrders();return response;
 });
}
bind('add-order',()=>busy($('add-order'),()=>editOrder()));
async function editPart(part=null) {
 const suppliers = await API.GetSuppliersLookup() ?? [];
 const p = part ?? {
  article: `DEMO-${randomDemoDigits(16)}`,
  name: t('Демонстрационная деталь'),
  stockQuantity: 10,
  purchasePrice: 500,
  retailPrice: 750,
  supplierId: suppliers[0]?.id,
 };
 openModal(part?'Редактирование детали':'Новая деталь',`<form id="modal-form"><div class="form-grid">${field('Артикул *','p-article',p.article,'text','required maxlength="50"')}${field('Наименование *','p-name',p.name,'text','required maxlength="150"')}${field('Остаток *','p-stock',p.stockQuantity,'number','required min="0" max="2147483647" step="1"')}${field('Закупочная цена, ₽ *','p-purchase',p.purchasePrice,'number','required min="0" max="99999999.99" step="0.01"')}${field('Розничная цена, ₽ *','p-retail',p.retailPrice,'number','required min="0" max="99999999.99" step="0.01"')}<label>${t("Поставщик *")}<select id="p-supplier" required>${options(suppliers,p.supplierId)}</select></label></div>${formActions()}</form>`);
 bindModalForm(async()=>{const dto={id:part?.id||0,article:$('p-article').value.trim(),name:$('p-name').value.trim(),stockQuantity:Number($('p-stock').value),purchasePrice:Number($('p-purchase').value),retailPrice:Number($('p-retail').value),supplierId:Number($('p-supplier').value)};const response=await(part?API.UpdateSparePart(dto):API.CreateSparePart(dto));if(response.success)await loadParts();return response;});
}
bind('add-part',()=>busy($('add-part'),()=>editPart()));
function confirmDelete(text,action) { openModal('Подтверждение удаления',`<form id="modal-form"><p>${escapeHTML(t(text))}</p><p class="muted">${t("Это действие нельзя отменить.")}</p>${formActions('Да, удалить')}</form>`);bindModalForm(action); }
$('orders-table').addEventListener('click',async(event)=>{
 const button=event.target.closest('[data-order-action]');if(!button)return;const order=state.orders.find(o=>o.id===Number(button.dataset.id));if(!order)return;
 try{await busy(button,async()=>{
  if(button.dataset.orderAction==='edit')await editOrder(order);
  else if(button.dataset.orderAction==='delete')confirmDelete(t('Вы действительно хотите удалить заказ №{number}?', {number: order.orderNumber}),async()=>{const r=await API.DeleteOrder(order.id);if(r.success)await loadOrders();return r;});
  else {const d=await API.GetOrderComposition(order.id);openModal(t('Состав заказа {number}', {number: order.orderNumber}),`<h3>${t("Выявленные дефекты")}</h3><ul class="order-composition-list" role="list">${(d.faults?.length?d.faults:[t('Дефекты не указаны')]).map(v=>`<li>${escapeHTML(v)}</li>`).join('')}</ul><h3>${t("Использованные запчасти")}</h3><ul class="order-composition-list" role="list">${(d.parts?.length?d.parts:[t('Запчасти не указаны')]).map(v=>`<li>${escapeHTML(v)}</li>`).join('')}</ul><div class="form-actions"><button data-close>${t("Закрыть")}</button></div>`);}
 });}catch(error){toast(error,true);}
});
$('parts-table').addEventListener('click',async(event)=>{
 const button=event.target.closest('[data-part-action]');if(!button)return;const part=state.parts.find(p=>p.id===Number(button.dataset.id));if(!part)return;
 try{if(button.dataset.partAction==='edit')await busy(button,()=>editPart(part));else confirmDelete(t('Удалить деталь «{name}»?', {name: part.name}),async()=>{const r=await API.DeleteSparePart(part.id);if(r.success)await loadParts();return r;});}catch(error){toast(error,true);}
});

function renderResult(id, data, kind, term = '', actions) {
 if (!data) {
  $(id).innerHTML = '<tbody>' + emptyRow(1, 'Нет данных') + '</tbody>';
  return;
 }
 const search = term.toLocaleLowerCase(locale());
 const rows = sorted((data.rows ?? []).filter(row => row.some(value => String(value ?? '').toLocaleLowerCase(locale()).includes(search))), kind);
 const header = tableHeader(data.columns.map((name, index) => [index, name]), kind, Boolean(actions));
 const body = rows.length ? rows.map(row =>
  `<tr>${row.map(value => `<td>${escapeHTML(value ?? '—')}</td>`).join('')}${actions ? actions(row) : ''}</tr>`
 ).join('') : emptyRow(Math.max(data.columns.length, 1) + Number(Boolean(actions)), 'Нет данных по заданным условиям');
 $(id).innerHTML = `<thead>${header}</thead><tbody>${body}</tbody>`;
}

const personNamePattern = String.raw`\p{L}[\p{L}\p{M}]*([ '’\-]\p{L}[\p{L}\p{M}]*)*`;
const addressNumberPattern = String.raw`[0-9]*[1-9][0-9]*\p{L}*((/|-| *([кК]\.?|[кК][оО][рР][пП](\.?|[уУ][сС])|[сС][тТ][рР](\.?|[оО][еЕ][нН][иИ][еЕ])) *)[0-9]*[1-9][0-9]*\p{L}*)*`;
const phonePattern = String.raw`(?=([^0-9]*[0-9]){10,15}[^0-9]*$)\+?([0-9]([ \-]?[0-9])*[ \-]?)?(\([0-9]{2,5}\)[ \-]?)?[0-9]([ \-]?[0-9])*`;
const personNameAttributes = `maxlength="100" pattern="${personNamePattern}" title="Буквы, пробел, дефис или апостроф"`;
const addressNumberAttributes = `maxlength="15" pattern="${addressNumberPattern}" title="Номер, например 12, 12А или 50/2"`;
const bankAccountAttributes = 'required inputmode="numeric" maxlength="20" pattern="[0-9]{20}" title="20 цифр"';
const addressFields = {
 city_id: ['Город', 'select'],
 street_id: ['Улица', 'select'],
 house_number: ['Номер дома', 'text', `required ${addressNumberAttributes}`],
};
const phoneField = ['Телефон', 'tel', `required maxlength="20" pattern="${phonePattern}" title="10–15 цифр, допускаются плюс, пробелы, скобки и дефисы"`];
const organizationFields = {
 name: ['Наименование', 'text', 'required maxlength="200"'],
 abbreviation: ['Организационно-правовая форма', 'text', 'required maxlength="10"'],
 ok_code: ['Код ОКВЭД', 'text', 'required maxlength="8" pattern="[0-9]{2}([.][0-9]|[.][0-9]{2}([.][0-9]{1,2})?)?" title="Код ОКВЭД, например 95.22"'],
 phone: phoneField,
 ...addressFields,
 head_surname: ['Фамилия руководителя', 'text', `required ${personNameAttributes}`],
 head_first_name: ['Имя руководителя', 'text', `required ${personNameAttributes}`],
 head_patronymic: ['Отчество руководителя', 'text', personNameAttributes],
 inn: ['ИНН', 'text', 'required inputmode="numeric" maxlength="12" pattern="[0-9]{10}|[0-9]{12}" title="10 или 12 цифр"'],
 bank_id: ['Банк', 'select'],
 payment_account: ['Расчётный счёт', 'text', bankAccountAttributes],
 corr_account: ['Корреспондентский счёт', 'text', bankAccountAttributes],
};
const directoryForms = {
 individual: {
  title: 'Физическое лицо', add: 'Добавить физлицо',
  fields: {
   surname: ['Фамилия', 'text', `required ${personNameAttributes}`],
   first_name: ['Имя', 'text', `required ${personNameAttributes}`],
   patronymic: ['Отчество', 'text', personNameAttributes],
   phone: phoneField,
   ...addressFields,
   apartment_number: ['Квартира', 'text', addressNumberAttributes],
  },
 },
 legal: {
  title: 'Организация', add: 'Добавить организацию',
  fields: organizationFields,
 },
 items: {
  title: 'Техника', add: 'Добавить технику',
  fields: {
   item_type_id: ['Тип техники', 'select'],
   brand_id: ['Марка', 'select'],
   serial_number: ['Серийный номер', 'text', 'required maxlength="100"'],
   operation_months: ['Эксплуатация, мес.', 'number', 'required min="0" max="2147483647" step="1"'],
   photo_path: ['Путь к фото', 'text', 'maxlength="255"'],
  },
 },
 suppliers: {
  title: 'Поставщик', add: 'Добавить поставщика',
  fields: organizationFields,
 },
};

function randomDemoDigits(length) {
 return Array.from(crypto.getRandomValues(new Uint8Array(length)), byte => byte % 10).join('');
}

function demoLookupID(items, preferredName) {
 if (!items?.length) return undefined;
 const preferred = items.find(item => item.name === preferredName);
 return (preferred ?? items[Math.floor(Math.random() * items.length)]).id;
}

function directoryDefaults(kind, lookups) {
 if (kind === 'items') {
  return {
   item_type_id: demoLookupID(lookups.item_type_id, 'Телевизор'),
   brand_id: demoLookupID(lookups.brand_id, 'Samsung'),
   serial_number: `DEMO-${randomDemoDigits(16)}`,
   operation_months: 0,
   photo_path: 'photos/demo-equipment.jpg',
  };
 }

 const address = {
  phone: `+7000${randomDemoDigits(7)}`,
  city_id: demoLookupID(lookups.city_id),
  street_id: demoLookupID(lookups.street_id),
  house_number: String(1 + Math.floor(Math.random() * 100)),
 };
 if (kind === 'individual') {
  return {
   ...address, surname: 'Иванов', first_name: 'Иван', patronymic: 'Иванович',
   apartment_number: String(1 + Math.floor(Math.random() * 200)),
  };
 }

 const code = randomDemoDigits(10);
 const name = kind === 'suppliers' ? 'Пример поставщика' : 'Пример организации';
 return {
  ...address,
  name: `ООО «${name} ${code}»`,
  abbreviation: 'ООО',
  ok_code: kind === 'suppliers' ? '46.43' : '95.22',
  head_surname: 'Петров',
  head_first_name: 'Алексей',
  head_patronymic: 'Сергеевич',
  inn: `00${code}`,
  bank_id: demoLookupID(lookups.bank_id),
  payment_account: `00000${randomDemoDigits(15)}`,
  corr_account: `00001${randomDemoDigits(15)}`,
 };
}

const directoryKind = tab => tab === 'clients' ? 'individual' : tab;
let directoryRequest = 0;

async function loadDirectory() {
 const tab = state.tab;
 const generation = state.generation;
 const request = ++directoryRequest;
 $('add-directory-record').textContent = t(directoryForms[directoryKind(tab)].add);
 show($('add-legal-client'), tab === 'clients');
 state.directory = null;
 renderDirectory();
 try {
  const data = await API.GetDirectory(tab);
  if (request !== directoryRequest || generation !== state.generation || tab !== state.tab) return;
  state.directory = data;
  renderDirectory();
 } catch (error) {
  if (request === directoryRequest && generation === state.generation && tab === state.tab) toast(error, true);
 }
}

function renderDirectory() {
 const directory = state.directory;
 if (!directory) {
  renderResult('directory-table', null, 'directory');
  return;
 }
 const rows = new Map(directory.rows.map(record => {
  const values = state.tab === 'clients' ? [t(record.values[0]), ...record.values.slice(1)] : record.values;
  return [values, record];
 }));
 renderResult('directory-table', {columns: directory.columns, rows: [...rows.keys()]}, 'directory',
  $('directory-search').value.trim(), values => {
   const {id, kind} = rows.get(values);
   const attributes = `type="button" data-directory-id="${id}" data-directory-kind="${escapeHTML(kind)}"`;
   return `<td><div class="actions"><button ${attributes} data-directory-action="edit">${t("Изменить")}</button><button ${attributes} data-directory-action="delete" class="quiet-danger">${t("Удалить")}</button></div></td>`;
  });
}

async function editDirectoryRecord(kind, id = 0) {
 const tab = state.tab;
 const generation = state.generation;
 const definition = directoryForms[kind];
 const [lookups, saved] = await Promise.all([
  API.GetDirectoryLookups(tab),
  id ? API.GetDirectoryRecord(kind, id) : null,
 ]);
 if (generation !== state.generation || tab !== state.tab) return;
 const record = id ? saved : directoryDefaults(kind, lookups);
 const fields = Object.entries(definition.fields);
 const inputs = fields.map(([key, [label, type, attrs]]) => type === 'select'
  ? `<label>${t(label)}<select id="dir-${key}" required><option value="">${t("Выберите значение")}</option>${options(lookups[key], record[key])}</select></label>`
  : field(label, `dir-${key}`, record[key] ?? '', type, attrs)
 ).join('');
 openModal(id ? definition.title : definition.add,
  `<form id="modal-form"><div class="form-grid">${inputs}</div>${formActions()}</form>`);
 bindModalForm(async () => {
  const entry = {kind, id};
  for (const [key, [, type]] of fields) {
   const value = $(`dir-${key}`).value;
   entry[key] = type === 'select' || type === 'number' ? Number(value) : value.trim();
  }
  const response = await API.SaveDirectoryRecord(entry);
  if (response.success && generation === state.generation && tab === state.tab) await loadDirectory();
  return response;
 });
}

bind('add-directory-record', () => busy($('add-directory-record'), () => editDirectoryRecord(directoryKind(state.tab))));
bind('add-legal-client', () => busy($('add-legal-client'), () => editDirectoryRecord('legal')));
bind('refresh-directory', () => busy($('refresh-directory'), loadDirectory));
$('directory-search').addEventListener('input', renderDirectory);
bindSort('directory-table', 'directory', renderDirectory);
$('directory-table').addEventListener('click', event => {
 const button = event.target.closest('[data-directory-action]');
 if (!button) return;
 const {directoryAction, directoryKind: kind, directoryId} = button.dataset;
 const id = Number(directoryId);
 if (directoryAction === 'edit') {
  busy(button, () => editDirectoryRecord(kind, id)).catch(error => toast(error, true));
  return;
 }
 const tab = state.tab;
 const generation = state.generation;
 confirmDelete('Удалить запись из справочника?', async () => {
  const response = await API.DeleteDirectoryRecord(kind, id);
  if (response.success && generation === state.generation && tab === state.tab) await loadDirectory();
  return response;
 });
});

const reports=[
 {name:'Выработка и загрузка мастеров по выполненным ремонтам',sql:`SELECT concat_ws(' ',e.surname,e.first_name,e.patronymic) AS "Мастер",
 COUNT(o.id) AS "Выполнено ремонтов", COALESCE(SUM(o.total_cost),0) AS "Выручка, ₽",
 e.daily_order_limit AS "Лимит в день",
 COALESCE(SUM((SELECT COALESCE(SUM(f.repair_hours),0) FROM order_faults ofa JOIN faults f ON f.id=ofa.fault_id WHERE ofa.order_id=o.id)),0) AS "Нормо-часы"
FROM employees e JOIN positions p ON p.id=e.position_id
LEFT JOIN orders o ON o.master_id=e.id AND o.status='issued'
WHERE p.name ILIKE '%мастер%'
GROUP BY e.id ORDER BY "Выполнено ремонтов" DESC`},
 {name:'Заказы за текущий период со статусами и суммами',sql:`SELECT o.order_number AS "Заказ",o.acceptance_date AS "Принят",
 CASE o.status WHEN 'diagnostics' THEN 'Диагностика' WHEN 'repair' THEN 'Ремонт' WHEN 'ready' THEN 'Готов' ELSE 'Выдан' END AS "Статус",
 o.total_cost AS "Сумма, ₽",concat_ws(' ',e.surname,e.first_name) AS "Мастер"
FROM orders o JOIN employees e ON e.id=o.master_id
WHERE o.acceptance_date >= date_trunc('month',CURRENT_DATE)
 AND o.acceptance_date < date_trunc('month',CURRENT_DATE)+INTERVAL '1 month'
ORDER BY o.acceptance_date DESC`},
 {name:'Критические остатки запчастей с данными поставщиков',sql:`SELECT p.article AS "Артикул",p.name AS "Деталь",p.stock_quantity AS "Остаток",
 s.name AS "Поставщик",s.sales_phone AS "Телефон"
FROM spare_parts p JOIN suppliers s ON s.id=p.supplier_id
WHERE p.stock_quantity <= 5 ORDER BY p.stock_quantity,p.name`},
];
function renderReportPresets() {
 const select = $('report-preset');
 const selected = select.value || '0';
 select.innerHTML = reports.map((report, index) => `<option value="${index}">${escapeHTML(t(report.name))}</option>`).join('');
 select.value = selected;
}

function displayedReport() {
 const report = state.report;
 if (!report || state.reportPreset < 0 || currentLanguage() === 'ru') return report;
 const status = state.reportPreset === 1 ? report.columns.indexOf('Статус') : -1;
 const rows = status < 0 ? report.rows : report.rows.map(row => row.map((value, index) => index === status ? t(value) : value));
 return {...report, rows, columns: report.columns.map(column => t(column))};
}

function renderReport() {
 const report = displayedReport();
 renderResult('report-table', report, 'report');
 if (report) {
  const message = report.truncated ? '{count} строк · результат ограничен 1000 строками' : '{count} строк';
  $('result-count').textContent = t(message, {count: report.rows.length.toLocaleString(locale())});
 } else {
  $('result-count').textContent = t($('sql-error').hidden ? 'Запрос ещё не выполнен' : 'Ошибка выполнения');
 }
}

$('sql-editor').value = reports[0].sql;
$('report-preset').addEventListener('change', () => {
 $('sql-editor').value = reports[Number($('report-preset').value)].sql;
});
bind('run-sql', () => busy($('run-sql'), async () => {
 errorText('sql-error', '');
 state.report = null;
 state.reportPreset = -1;
 $('export-csv').disabled = true;
 renderReport();
 const generation = state.generation;
 const query = $('sql-editor').value;
 try {
  const data = await API.ExecuteSQL(query);
  if (generation !== state.generation) return;
  state.report = data;
  state.reportPreset = reports.findIndex(report => report.sql.trim() === query.trim());
  renderReport();
  $('export-csv').disabled = !data.columns.length;
 } catch (error) {
  if (generation !== state.generation) return;
  errorText('sql-error', error);
  renderReport();
 }
}));
bindSort('report-table', 'report', renderReport);
bind('export-csv',()=>busy($('export-csv'),async()=>{const r=requireSuccess(await API.ExportCSV(displayedReport()));toast(r.message);}));

function drawCharts(data) {
 Object.values(state.charts).forEach(chart=>chart.destroy());state.charts={};
 const styles=getComputedStyle(document.documentElement), text=styles.getPropertyValue('--text').trim(),grid=styles.getPropertyValue('--line').trim();
 const accent=styles.getPropertyValue('--accent').trim();
 const accentOutline=styles.getPropertyValue('--primary').trim();
 const palette=[accent,'#e3a746','#9867d7','#8e9984'];
 for(const key of ['monthly','statuses','parts']){
  const series=data[key],doughnut=key==='statuses';
  state.charts[key]=new Chart($(`chart-${key}`),{type:doughnut?'doughnut':'bar',data:{labels:(series.labels||[]).map(label=>doughnut ? t(statusNames[label] || label) : label),datasets:[{label:t(key === 'monthly' ? 'Выручка, ₽' : 'Количество'),data:series.values||[],backgroundColor:doughnut?palette:accent,borderRadius:doughnut?0:5,borderColor:doughnut?styles.getPropertyValue('--card').trim():accentOutline,borderWidth:1,maxBarThickness:50}]},options:{responsive:true,maintainAspectRatio:false,animation:false,indexAxis:key==='parts'?'y':'x',plugins:{legend:{display:doughnut,position:'bottom',labels:{color:text,padding:18}},tooltip:{callbacks:{label:ctx=>key==='monthly'?money(ctx.raw):`${ctx.raw} ${t('шт.')}`}}},...(doughnut?{cutout:'72%'}:{scales:{x:{ticks:{color:text},grid:{display:key==='parts',color:grid}},y:{beginAtZero:true,ticks:{color:text,precision:0},grid:{color:grid,display:key!=='parts'}}}})},plugins:[{id:'emptyMessage',afterDraw(chart){if(!chart.data.datasets[0].data.some(Number)){const {ctx,chartArea}=chart;ctx.save();ctx.fillStyle=text;ctx.textAlign='center';ctx.font='13px Segoe UI';ctx.fillText(t('Нет данных за выбранный период'),(chartArea.left+chartArea.right)/2,(chartArea.top+chartArea.bottom)/2);ctx.restore();}}}]});
 }
}
function renderAnalytics(dashboard) {
 const defectRate = new Intl.NumberFormat(locale(), {
  style: 'percent', minimumFractionDigits: 1, maximumFractionDigits: 1,
 }).format(dashboard.defectRate / 100);
 const indicators = [
  ['Выручка сервиса', money(dashboard.revenue), 'Выданные заказы'],
  ['Всего заказов', dashboard.total.toLocaleString(locale()), 'За выбранный период'],
  ['Заказов в работе', dashboard.active.toLocaleString(locale()), 'Диагностика и ремонт'],
  ['Гарантийный брак', defectRate, 'От выданных заказов'],
 ];
 $('kpi-grid').innerHTML = indicators.map(([label, value, note]) =>
  `<article class="kpi"><span>${t(label)}</span><strong>${escapeHTML(value)}</strong><small>${t(note)}</small></article>`
 ).join('');
 drawCharts(dashboard);
 const time = state.analyticsUpdatedAt.toLocaleTimeString(locale());
 $('analytics-updated').textContent = t('Обновлено в {time}', {time});
}

async function loadAnalytics() {
 const from=$('date-from').value,to=$('date-to').value;errorText('analytics-error','');
 if(!from||!to||from>to){errorText('analytics-error','Укажите корректный диапазон дат');return;}
 const generation=state.generation;
 $('apply-dates').disabled=true;$('refresh-analytics').disabled=true;
 try {
  const data = await API.GetAnalytics(from, to);
  if (generation !== state.generation) return;
  state.dashboard = data;
  state.analyticsUpdatedAt = new Date();
  renderAnalytics(data);
 } catch (error) {
  if (generation === state.generation) errorText('analytics-error', error);
 } finally {
  $('apply-dates').disabled = false;
  $('refresh-analytics').disabled = false;
 }
}
bind('apply-dates',loadAnalytics);bind('refresh-analytics',loadAnalytics);
document.querySelectorAll('[data-export-chart]').forEach(button=>button.addEventListener('click',async()=>{
 try{await busy(button,async()=>{const chart=state.charts[button.dataset.exportChart];if(!chart)throw new Error('Сначала загрузите график');const canvas=document.createElement('canvas');canvas.width=chart.canvas.width;canvas.height=chart.canvas.height;const ctx=canvas.getContext('2d');ctx.fillStyle=getComputedStyle(document.documentElement).getPropertyValue('--card');ctx.fillRect(0,0,canvas.width,canvas.height);ctx.drawImage(chart.canvas,0,0);toast(requireSuccess(await API.ExportChart(canvas.toDataURL('image/png'))).message);});}catch(error){toast(error,true);}
}));
bind('btn-about',()=>openModal('О программе',`<p><strong>${t("ИС Сервисный центр")}</strong> <span class="pill">1.0.0</span></p><p>${t("Дисциплина: «Базы данных»")}</p><p>${t("Выполнил: студент Дружин Степан Вадимович, гр. АВТ-412.")}</p><p>${t("Проверил: ассистент каф. АСУ Антонянц Е. Н.")}</p><p class="muted">Go · Wails v2 · PostgreSQL 16 · HTML5 · CSS3 · Vanilla JavaScript · Vite · Chart.js</p><div class="form-actions"><button data-close class="primary">${t("Понятно")}</button></div>`));
bind('btn-change-pass',()=>{
 openModal('Сменить пароль',`<form id="modal-form"><div class="form-grid">${field('Текущий пароль *','old-password','','password','required autocomplete="current-password"')}${field('Новый пароль *','new-password','','password','required minlength="6" autocomplete="new-password"')}</div><p class="table-note">${t("Новый пароль должен содержать не менее 6 символов.")}</p>${formActions('Изменить пароль')}</form>`);
 bindModalForm(()=>API.ChangePassword($('old-password').value,$('new-password').value));
});
bind('btn-settings', () => {
 openModal('Настройка', $('settings-content').innerHTML);
 translateMarkup($('modal-body'));
 $('theme-toggle').setAttribute('aria-pressed', String(document.documentElement.dataset.theme === 'dark'));
 renderSettingsLanguage();
 $('language-toggle').addEventListener('click', () => applyLanguage(currentLanguage() === 'ru' ? 'en' : 'ru'));
});

function renderSettingsLanguage() {
 $('modal-title').textContent = t('Настройка');
 const label = t(currentLanguage() === 'ru' ? 'Русский' : 'Английский');
 $('settings-current-language').textContent = t('Язык интерфейса: {language}', {language: label});
}

function applyLanguage(language) {
 setLanguage(language);
 translateMarkup();
 const title = t('ИС Сервисный центр');
 document.title = title;
 if (window.runtime?.WindowSetTitle) WindowSetTitle(title);
 $('today').textContent = new Date().toLocaleDateString(locale(), {day: 'numeric', month: 'long', year: 'numeric'});
 messages.forEach((message, id) => {
  const element = $(id);
  if (element) element.textContent = translateMessage(message);
 });
 renderReportPresets();
 renderReport();
 if ($('settings-current-language')) renderSettingsLanguage();
 if (!state.user) return;
 configureNavigation(permissions[state.user.role] || []);
 $('user-role').textContent = t(roleNames[state.user.role] || state.user.role);
 if (state.tab) renderPageHeading(state.tab);
 if (state.tab === 'orders') renderOrders();
 else if (state.tab === 'parts') renderParts();
 else if (directorySections.includes(state.tab)) {
  $('add-directory-record').textContent = t(directoryForms[directoryKind(state.tab)].add);
  renderDirectory();
 } else if (state.tab === 'analytics' && state.dashboard) renderAnalytics(state.dashboard);
}

function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  document.querySelectorAll('[data-theme-toggle]').forEach(button => button.setAttribute('aria-pressed', String(theme === 'dark')));
  try { localStorage.setItem('service-center-theme', theme); } catch {}
  if (state.dashboard && state.tab === 'analytics') drawCharts(state.dashboard);
}

document.addEventListener('click', event => {
  if (event.target.closest('[data-theme-toggle]')) {
    setTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark');
  }
});

let theme = 'light';
try {
  if (localStorage.getItem('service-center-theme') === 'dark') theme = 'dark';
} catch {}
setTheme(theme);
applyLanguage(currentLanguage());
$('date-from').value=`${new Date().getFullYear()}-01-01`;$('date-to').value=localDate();
