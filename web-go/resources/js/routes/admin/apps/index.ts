import { paramRoute, route } from '../../route';

export const index = route('get', '/admin/apps');
export const show = paramRoute('get', '/admin/apps/{app}');
export const update = paramRoute('put', '/admin/apps/{app}');
