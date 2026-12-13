import { route } from '../route';

export const notice = route('get', '/email/verify');
export const send = route('post', '/email/verification-notification');
