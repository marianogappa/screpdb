import { getLocale } from './i18nContext';

const DISCORD_PROFILE_URL = 'https://discord.com/users/516408972652183576';
const KAKAO_OPEN_CHAT_URL = 'https://open.kakao.com/o/sKTnIQ0i';

export const chatUrl = () => (getLocale() === 'ko' ? KAKAO_OPEN_CHAT_URL : DISCORD_PROFILE_URL);
