for(const b of document.querySelectorAll(".copy")){const t=document.documentElement.dataset;b.textContent=t.copy;b.addEventListener("click",async()=>{const c=b.closest(".code").querySelector("code");try{await navigator.clipboard.writeText(c.textContent);b.textContent=t.copied;setTimeout(()=>b.textContent=t.copy,1600)}catch{const r=document.createRange();r.selectNodeContents(c);const s=getSelection();s.removeAllRanges();s.addRange(r);c.closest("pre").focus()}})}for(const p of document.querySelectorAll("pre"))p.tabIndex=0;
for(const menu of document.querySelectorAll(".language-picker")){
 document.addEventListener("pointerdown",e=>{if(menu.open&&!menu.contains(e.target))menu.open=false});
 menu.addEventListener("keydown",e=>{if(e.key==="Escape"&&menu.open){menu.open=false;menu.querySelector("summary").focus();}});
}
for(const menu of document.querySelectorAll(".mobile-contents")){
 menu.addEventListener("keydown",e=>{if(e.key==="Escape"&&menu.open){menu.open=false;menu.querySelector("summary").focus();}});
}

