export interface BearPalette {
 background: string; surface: string; elevated: string; soft: string; line: string;
 text: string; muted: string; cyan: string; onAccent: string;
 green: string; amber: string; coral: string; dangerSurface: string; dangerLine: string;
}
export const BRAND: BearPalette={
 // HarmonyOS 7 light theme: airy ice-white surfaces, ink text and a clear
 // azure accent. Keep semantic colors darker for readable text on white.
 background:'#F3F7FC',surface:'#FFFFFF',elevated:'#F4F8FD',soft:'#E7F1FF',line:'#D9E5F3',
 text:'#17212E',muted:'#62738A',cyan:'#0A66F5',onAccent:'#FFFFFF',
 green:'#0B8F4D',amber:'#AD5F00',coral:'#CE3F3D',dangerSurface:'#FFF1F0',dangerLine:'#F4C3BF'
};
// Native controls and custom surfaces share the same light HarmonyOS palette.
export const BEAR_THEME: CustomTheme={colors:{
 brand:BRAND.cyan,warning:BRAND.amber,alert:BRAND.coral,confirm:BRAND.cyan,
 fontPrimary:BRAND.text,fontSecondary:BRAND.muted,fontTertiary:BRAND.muted,
 fontEmphasize:BRAND.cyan,fontOnPrimary:BRAND.onAccent,
 iconPrimary:BRAND.text,iconSecondary:BRAND.muted,iconEmphasize:BRAND.cyan,
 backgroundPrimary:BRAND.background,backgroundSecondary:BRAND.surface,backgroundTertiary:BRAND.soft,
 compBackgroundPrimary:BRAND.surface,compBackgroundSecondary:BRAND.soft,
 compBackgroundTertiary:BRAND.soft,compBackgroundEmphasize:BRAND.cyan,
 compEmphasizeSecondary:BRAND.soft,compDivider:BRAND.line,
 interactiveFocus:BRAND.cyan,interactiveActive:BRAND.cyan
}};
