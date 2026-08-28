# 🌐 Normas de Soporte Bilingüe & Internacionalización (i18n)

Este documento detalla los lineamientos para el mantenimiento trilingüe del proyecto (**Español, Inglés y Portugués**).

---

## 🏛️ Filosofía de Documentación Trilingüe

1. **README Raíz Trilingüe Sincronizado**:
   * El archivo `README.md` principal debe mantenerse rigurosamente sincronizado en los tres idiomas:
     * 🇨🇴 Español (`#español`)
     * 🇺🇸 English (`#english`)
     * 🇧🇷 Português (`#português`)
   * Cada modificación en una sección en español (nuevas características, cambios en comandos) debe replicarse en inglés y portugués.

2. **Wiki Interna en Español (`01-wiki/`)**:
   * Todos los 10 archivos de la wiki técnica se redactan en **Español** para garantizar la máxima comprensión y rapidez técnica para el equipo de desarrollo.

---

## 📝 Guía para Agregar Nuevas Traducciones en el README

Al incorporar una nueva característica o comando al `README.md`:

1. Localiza el bloque de la sección correspondiente en `<h2 id="español">🇨🇴 Español</h2>`.
2. Realiza la modificación requerida.
3. Dirígete a `<h2 id="english">🇺🇸 English</h2>` y añade la versión técnica en inglés.
4. Dirígete a `<h2 id="português">🇧🇷 Português</h2>` y añade la versión técnica en portugués.
5. Verifica que los enlaces de navegación de la cabecera continúen apuntando a los anclas `#español`, `#english` y `#português`.
