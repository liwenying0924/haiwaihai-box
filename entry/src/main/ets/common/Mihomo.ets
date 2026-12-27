import { initCore, startCore, stopCore, getCoreStatus, notifyProtected } from 'libhaiwaihai.so';

export interface MihomoCoreStatus {
 running: boolean;
 startedAt: number;
 version: string;
 error: string;
 stage?: string;
}

export interface MihomoStartOptions {
 configPath: string;
 controllerAddr: string;
 secret: string;
 mtu: number;
 tunIPv4: string;
 tunIPv6: string;
 dnsHijack: string[];
}

export function initMihomo(homeDir: string): void {
 const error: string=initCore(homeDir);
 if(error && error.length>0){throw new Error(error);}
}

export async function startMihomoCore(fd: number, options: MihomoStartOptions,
 protect: (id: number, fd: number) => void): Promise<void> {
 const error: string=await startCore(fd,JSON.stringify(options),protect);
 if(error && error.length>0){throw new Error(error);}
}

export function stopMihomoCore(): void {
 try {stopCore();} catch(_error) {}
}

export function mihomoCoreStatus(): MihomoCoreStatus {
 try {
  return JSON.parse(getCoreStatus()) as MihomoCoreStatus;
 } catch(_error) {
  return {running:false,startedAt:0,version:'',error:'Mihomo 状态读取失败'};
 }
}

export function mihomoVersionLabel(): string {
 const version: string=mihomoCoreStatus().version || '';
 return version.length>0?'v'+version.replace(/^v/,''):'Mihomo';
}

export function notifyMihomoProtected(id: number): void {
 notifyProtected(id);
}
