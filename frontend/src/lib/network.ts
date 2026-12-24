import {ref} from 'vue';
export const offline=ref(navigator.onLine===false);
export const reconnected=ref(false);
export function updateNetwork(){
 const wasOffline=offline.value;
 offline.value=navigator.onLine===false;
 if(offline.value)reconnected.value=false;
 else if(wasOffline)reconnected.value=true;
}
