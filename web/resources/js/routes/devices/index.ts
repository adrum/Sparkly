import { paramRoute, route } from '../route';

export const store = route('post', '/devices');
export const update = paramRoute('put', '/devices/{device}');
export const destroy = paramRoute('delete', '/devices/{device}');
export const enroll = route('get', '/devices/enroll');
