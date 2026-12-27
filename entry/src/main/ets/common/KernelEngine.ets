import { readPrivate, writePrivate } from './Store';

export const KERNEL_SINGBOX: string='singbox';
export const KERNEL_MIHOMO: string='mihomo';

interface KernelSelection {
 engine: string;
 updatedAt: number;
}

export function loadKernelEngine(dir: string): string {
 try {
  const saved: KernelSelection=JSON.parse(readPrivate(`${dir}/kernel-engine.json`)) as KernelSelection;
  return saved.engine===KERNEL_MIHOMO?KERNEL_MIHOMO:KERNEL_SINGBOX;
 } catch(_error) {
  return KERNEL_SINGBOX;
 }
}

export function saveKernelEngine(dir: string, engine: string): void {
 const selection: KernelSelection={engine:engine===KERNEL_MIHOMO?KERNEL_MIHOMO:KERNEL_SINGBOX,updatedAt:Date.now()};
 writePrivate(`${dir}/kernel-engine.json`,JSON.stringify(selection));
}

export function kernelEngineLabel(engine: string): string {
 return engine===KERNEL_MIHOMO?'Mihomo · Clash':'sing-box';
}

// The importer has already validated/converted the response before this runs.
// Only formats with an unambiguous best engine are auto-selected; unknown
// responses keep the user's previous choice instead of guessing.
export function recommendedKernelForSniff(sniff: string): string {
 const result: string=(sniff || '').trim();
 if(result.startsWith('Clash YAML') || result.startsWith('Clash JSON')){return KERNEL_MIHOMO;}
 if(result.startsWith('sing-box JSON') || result.startsWith('节点 URI 列表') || result.startsWith('Base64 节点列表')){return KERNEL_SINGBOX;}
 return '';
}
