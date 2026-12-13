import { paramRoute, route } from '../route';

export const index = route('get', '/apps');
export const show = paramRoute('get', '/apps/{app}');
