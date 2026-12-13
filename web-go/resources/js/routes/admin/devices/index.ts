import { paramRoute, route } from '../../route';

export const index = route('get', '/admin/devices');
export const register = paramRoute('post', '/admin/devices/{device}/register');
