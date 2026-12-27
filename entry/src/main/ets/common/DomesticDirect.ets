import { bundleManager } from '@kit.AbilityKit';
import { BusinessError } from '@kit.BasicServicesKit';
import { vpnExtension } from '@kit.NetworkKit';
import { hilog } from '@kit.PerformanceAnalysisKit';
import { readPrivate, writePrivate } from './Store';
import { VpnScope, validateVpnScope } from './VpnScope';
import { DOMESTIC_APPS, DOMESTIC_CATALOG_VERSION, DomesticAppItem } from './DomesticCatalog';

export interface DomesticDirectState {
 enabled: boolean;
 installed: string[];
 manual: string[];
 excluded: string[];
 scannedAt: number;
 catalogVersion: number;
}

export function defaultDomesticDirect(): DomesticDirectState {
 return {enabled:false,installed:[],manual:[],excluded:[],scannedAt:0,catalogVersion:DOMESTIC_CATALOG_VERSION};
}

function validCatalogPackage(name: string, catalogOnly: boolean): boolean {
 if(typeof name!=='string' || name.length===0 || name.length>127 || !/^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)+$/.test(name)){return false;}
 if(!catalogOnly){return true;}
 return DOMESTIC_APPS.some((item: DomesticAppItem): boolean => item.bundleName===name);
}

export function normalizeDomesticDirect(value: DomesticDirectState): DomesticDirectState {
 const installed: string[]=[];
 const manual: string[]=[];
 const excluded: string[]=[];
 if(Array.isArray(value.installed)){
  for(const name of value.installed){
   if(validCatalogPackage(name,true) && !installed.includes(name)){installed.push(name);}
  }
 }
 if(Array.isArray(value.manual)){
  for(const name of value.manual){
   if(validCatalogPackage(name,true) && !manual.includes(name)){manual.push(name);}
  }
 }
 if(Array.isArray(value.excluded)){
  for(const name of value.excluded){
   if(validCatalogPackage(name,false) && !excluded.includes(name)){excluded.push(name);}
  }
 }
 return {enabled:value.enabled===true,installed:installed,manual:manual,excluded:excluded,scannedAt:value.scannedAt>0?value.scannedAt:0,catalogVersion:DOMESTIC_CATALOG_VERSION};
}

export function loadDomesticDirect(dir: string): DomesticDirectState {
 try {
  const raw: string=readPrivate(`${dir}/domestic-direct.json`);
  const value: DomesticDirectState=JSON.parse(raw) as DomesticDirectState;
  return normalizeDomesticDirect(value);
 } catch(_error) {
  return defaultDomesticDirect();
 }
}

export function saveDomesticDirect(dir: string, value: DomesticDirectState): DomesticDirectState {
 const clean: DomesticDirectState=normalizeDomesticDirect(value);
 writePrivate(`${dir}/domestic-direct.json`,JSON.stringify(clean));
 return clean;
}

// HarmonyOS does not expose the installed-app list to ordinary third-party
// apps. Use the sanctioned canOpenLink probe with app-specific URL schemes that
// are declared in module.json5 querySchemes. Apps without a reliable unique
// scheme stay available for manual selection in the full built-in catalog.
export async function detectInstalledDomesticApps(): Promise<string[]> {
 const installed: string[]=[];
 for(const app of DOMESTIC_APPS){
  if(!app.probe){continue;}
  try {
   if(bundleManager.canOpenLink(app.probe)){installed.push(app.bundleName);}
  } catch(error) {
   const failure: BusinessError=error as BusinessError;
   hilog.warn(0x1700,'HaiwaihaiDomestic','app-link probe failed %{public}s code=%{public}d %{public}s',app.bundleName,failure.code,failure.message);
  }
 }
 return installed;
}

export function activeDomesticPackages(state: DomesticDirectState): string[] {
 if(!state.enabled){return [];}
 const candidates: string[]=[];
 for(const name of state.installed){if(!candidates.includes(name)){candidates.push(name);}}
 for(const name of state.manual){if(!candidates.includes(name)){candidates.push(name);}}
 return candidates.filter((name: string): boolean => !state.excluded.includes(name));
}

// The saved per-app scope remains the user's manual baseline. The domestic
// overlay is reversible: disabling it immediately restores the baseline.
export function effectiveVpnScope(base: VpnScope, domestic: DomesticDirectState): VpnScope {
 const baseline: VpnScope=validateVpnScope(base.mode,base.applications);
 const bypass: string[]=activeDomesticPackages(domestic);
 if(bypass.length===0){return {mode:baseline.mode,applications:[...baseline.applications]};}
 if(baseline.mode==='include'){
  return {mode:'include',applications:baseline.applications.filter((name: string): boolean => !bypass.includes(name))};
 }
 const merged: string[]=[];
 if(baseline.mode==='exclude'){
  for(const name of baseline.applications){if(!merged.includes(name)){merged.push(name);}}
 }
 for(const name of bypass){if(!merged.includes(name)){merged.push(name);}}
 if(merged.length>256){throw new Error('排除指定应用与国内软件直连合计超过 256 个应用，请减少手动排除名单');}
 return {mode:'exclude',applications:merged};
}

export function validateDomesticDirectForScope(base: VpnScope, domestic: DomesticDirectState): void {
 effectiveVpnScope(base,domestic);
}

export function applyVpnScopeWithDomestic(config: vpnExtension.VpnConfig, base: VpnScope, domestic: DomesticDirectState): vpnExtension.VpnConfig {
 const policy: VpnScope=effectiveVpnScope(base,domestic);
 config.trustedApplications=undefined;
 config.blockedApplications=undefined;
 if(policy.mode==='include'){config.trustedApplications=policy.applications;}
 if(policy.mode==='exclude'){config.blockedApplications=policy.applications;}
 return config;
}
