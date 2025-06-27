= Sistema de Gestion de Llamadas Telefonicas: Documentacion Trabajo Practico
Saibur <mirkosaibur@gmail.com> Zeolla <gianluze14@gmail.com> Fernandez <ferzmati@gmail.com> Deantueno <valendeantu@hotmail.com>
v1, {docdate}.
:title-page: :numbered: :source-highlighter: coderay :tabsize: 4

==Introduccion
Este trabajo practico desarrolla la construccion de un cliente en Go para administrar llamadas telefonicas.

== Descripcion 
Se explaya las operaciones disponibles que el programa ofrece a traves de un menu interactivo.
Permite a los operadores de un centro de atencion telefonica registrar, procesar y dar seguimiento a las solicitudes de los clientes

==Implementacion 
A continuacion se presenta los fragmentos del codigo mas importantes o relevantes

===Conexion a la base de datos [source,go]

func dbConnection() (*sql.DB, error) {// Abre una conexion Postgresql definida en variables de entorno o constantes}

===creacion y configuracion [source,go]

func crearDB() {...} func createTables() {...} func createPK(), create FK(){...} func eliminar PK(),
eliminarFK() {...} func cargarDatos() {...}

Cada funcion ejecuta sentencias SQL para preparar o limpiar la base de datos

===Stored Proccedures se define funciones PL/pgSQL para automatizar la logica del negocio

[source,sql]

Funciones auxiliares en Go invocan estos SP y devuelven valores de exito o codigo de error.

===Logica de llamados y tramites 

ingresarLlamado(idCliente int) int Ejecuta un sp_ingresar_llamado.

desistirLlamado(idCola int) bool Marca llamado como desistido.

atenderLlamado() bool Atiende el siguiente en cola.

altaTramite(idCola int, tipo, desc String) int Crea un tramite.

finalizarLlamado(idCola int) bool Cierra un llamado.

cerrarTramite(idTramite int, estado, resp string) bool Cierra tramite.

==Conclusiones Este sistema demuestra la integracion de Go con PostgreSql, el uso de SQL dinamico y el manejo de errores y transacciones.