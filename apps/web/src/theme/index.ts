import { createTheme, ThemeOptions } from '@mui/material/styles';
import { palette, TenantPalette } from './palette';
import { typography } from './typography';
import { breakpoints } from './breakpoints';
import { getComponentOverrides } from './overrides';

const defaultThemeOptions: ThemeOptions = {
  palette,
  typography,
  breakpoints,
  shape: { borderRadius: 8 },
  spacing: 8,
};

export const createAppTheme = (tenantPalette?: Partial<TenantPalette>) => {
  const mergedPalette = tenantPalette
    ? { ...palette, ...tenantPalette }
    : palette;

  const theme = createTheme({
    ...defaultThemeOptions,
    palette: mergedPalette,
  });

  theme.components = getComponentOverrides(theme);

  return theme;
};

export const defaultTheme = createAppTheme();
