export interface TenantPalette {
  primary: { main: string; light?: string; dark?: string };
  secondary: { main: string; light?: string; dark?: string };
  background: { default: string; paper: string };
}

export const palette: TenantPalette & Record<string, unknown> = {
  mode: 'dark',
  primary: {
    main: '#6C5CE7',
    light: '#A29BFE',
    dark: '#4834D4',
  },
  secondary: {
    main: '#00CEC9',
    light: '#81ECEC',
    dark: '#009688',
  },
  background: {
    default: '#0A0A0F',
    paper: '#14141F',
  },
  error: { main: '#FF6B6B' },
  warning: { main: '#FECA57' },
  success: { main: '#00B894' },
};
