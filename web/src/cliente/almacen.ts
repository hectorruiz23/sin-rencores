import { CREDENCIAL, PIN } from './protocolo'

export interface AlmacenSesion {
  leer(pin: string): string | null
  guardar(pin: string, credencial: string): void
  borrar(pin: string): void
}

interface AlmacenNavegador {
  getItem(clave: string): string | null
  setItem(clave: string, valor: string): void
  removeItem(clave: string): void
}

export const PREFIJO_SESION = 'sin-rencores:sesion:'

function claveDe(pin: string): string {
  return `${PREFIJO_SESION}${pin}`
}

function almacenPorDefecto(): AlmacenNavegador {
  try {
    if (typeof sessionStorage !== 'undefined') {
      return sessionStorage
    }
  } catch {
    // Almacenamiento restringido: se usa memoria temporal de la pestaña.
  }
  const memoria = new Map<string, string>()
  return {
    getItem: (clave) => memoria.get(clave) ?? null,
    setItem: (clave, valor) => {
      memoria.set(clave, valor)
    },
    removeItem: (clave) => {
      memoria.delete(clave)
    },
  }
}

/**
 * Identidad temporal por sala en la pestaña actual (`sessionStorage`).
 * Guarda solo la credencial privada asociada al PIN; sobrevive a la recarga de
 * la misma pestaña y desaparece al cerrarla o al limpiar la sesión.
 */
export function crearAlmacenSesion(almacen?: AlmacenNavegador): AlmacenSesion {
  const respaldo = almacen ?? almacenPorDefecto()
  return {
    leer(pin) {
      if (!PIN.test(pin)) return null
      let valor: string | null = null
      try {
        valor = respaldo.getItem(claveDe(pin))
      } catch {
        return null
      }
      if (valor === null) return null
      if (!CREDENCIAL.test(valor)) {
        try {
          respaldo.removeItem(claveDe(pin))
        } catch {
          // Sin almacenamiento no hay nada más que limpiar.
        }
        return null
      }
      return valor
    },
    guardar(pin, credencial) {
      if (!PIN.test(pin) || !CREDENCIAL.test(credencial)) return
      try {
        respaldo.setItem(claveDe(pin), credencial)
      } catch {
        // Si el navegador rechaza el almacenamiento, la sesión sigue en memoria.
      }
    },
    borrar(pin) {
      if (!PIN.test(pin)) return
      try {
        respaldo.removeItem(claveDe(pin))
      } catch {
        // Nada que hacer si el almacenamiento no está disponible.
      }
    },
  }
}
