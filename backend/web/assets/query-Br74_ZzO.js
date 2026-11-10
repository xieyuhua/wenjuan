function r(n){const e=new URLSearchParams;return Object.keys(n||{}).forEach(o=>{const t=n[o];t!=null&&t!==""&&e.append(o,String(t))}),e.toString()}export{r as t};
