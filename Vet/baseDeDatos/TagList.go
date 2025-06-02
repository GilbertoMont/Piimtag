package basededatos

import (
	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GetAllTags obtiene todos los registros de la tabla Tags, con la opción de filtrar por el campo Asignado.
func GetAllTags(c *gin.Context) {
	var tags []mo.Tag

	// Obtener el parámetro de consulta "asignado"
	asignadoStr := c.Query("asignado")

	// Verificar si se proporcionó un valor para "asignado"
	if asignadoStr != "" {
		var asignado bool
		// Convertir el valor de cadena a booleano
		if asignadoStr == "true" {
			asignado = true
		} else if asignadoStr == "false" {
			asignado = false
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Valor inválido para 'asignado'. Debe ser 'true' o 'false'."})
			return
		}

		// Consultar registros en la tabla Tags donde Asignado coincide con el valor proporcionado
		if err := setup.DB.Where("asignado = ?", asignado).Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	} else {
		// Consultar todos los registros en la tabla Tags si no se proporciona el filtro
		if err := setup.DB.Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	}

	// Responder con la lista de tags
	c.JSON(http.StatusOK, tags)
}

func GetAllRegisters(c *gin.Context) {
	var tags []mo.RegistroInventario

	// Obtener el parámetro de consulta "asignado"
	tipoStr := c.Query("tipo")

	// Verificar si se proporcionó un valor para "tipo"
	if tipoStr != "" {
		// Consultar registros en la tabla registros donde tipo coincide con el valor proporcionado
		if err := setup.DB.Where("Tipo = ?", tipoStr).Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	} else {
		// Consultar todos los registros en la tabla Tags si no se proporciona el filtro
		if err := setup.DB.Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	}

	// Responder con la lista de tags
	c.JSON(http.StatusOK, tags)
}

func GetAllSuscriptions(c *gin.Context) {
	var tags []mo.Suscripciones

	// Obtener el parámetro de consulta "asignado"
	tipoStr := c.Query("tipo")

	// Verificar si se proporcionó un valor para "tipo"
	if tipoStr != "" {
		// Consultar registros en la tabla registros donde tipo coincide con el valor proporcionado
		if err := setup.DB.Where("Tipo = ?", tipoStr).Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	} else {
		// Consultar todos los registros en la tabla Tags si no se proporciona el filtro
		if err := setup.DB.Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	}

	// Responder con la lista de tags
	c.JSON(http.StatusOK, tags)
}

func GetVentas(c *gin.Context) {
	var placas []mo.Placas

	// Obtener el parámetro de consulta "asignado"
	asignadoStr := c.Query("asignado")

	// Verificar si se proporcionó un valor para "asignado"
	if asignadoStr != "" {
		var asignado bool
		// Convertir el valor de cadena a booleano
		if asignadoStr == "true" {
			asignado = true
		} else if asignadoStr == "false" {
			asignado = false
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Valor inválido para 'asignado'. Debe ser 'true' o 'false'."})
			return
		}

		// Consultar registros en la tabla Tags donde Asignado coincide con el valor proporcionado
		if err := setup.DB.Where("status = ?", asignado).Find(&placas).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	} else {
		// Consultar todos los registros en la tabla Tags si no se proporciona el filtro
		if err := setup.DB.Find(&placas).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	}

	// Responder con la lista de tags
	c.JSON(http.StatusOK, placas)
}

func EntregarPlaca(c *gin.Context) {
	var compra mo.EntregaRequest

	// Decodificar el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&compra); err != nil {
		c.JSON(400, gin.H{
			"error": fmt.Sprintf("Error al leer los datos: %v", err),
		})
		return
	}

	// Buscar el registro de Placas usando el código recibido en el JSON
	var placa mo.Placas
	if err := setup.DB.Where("Codigo = ?", compra.Codigo).First(&placa).Error; err != nil {
		// Si no se encuentra el registro, devolver un error
		c.JSON(http.StatusNotFound, gin.H{"error": "Placa no encontrada"})
		return
	}

	var Veterinaria mo.Veterinarias
	// Busca al usuario por su correo electrónico
	if err := setup.DB.Where("UIDVets = ? ", compra.UIDVets).First(&Veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Actualizar los campos necesarios
	placa.Veterinaria = Veterinaria.Nombre
	placa.FechaEntrega = time.Now() // Asignamos la fecha de entrega actual
	placa.Status = true             // Marcamos la placa como entregada
	placa.UIDTag = compra.UIDTag    // Asignamos el UID del Tag recibido en la solicitud

	// Intentamos guardar los cambios en la base de datos
	if err := setup.DB.Save(&placa).Error; err != nil {
		c.JSON(500, gin.H{
			"error": fmt.Sprintf("Error al actualizar el registro en la base de datos: %v", err),
		})
		return
	}

	// Registrar mensaje de éxito
	log.Println("Compra actualizada exitosamente.")

	// Devolver una respuesta exitosa
	c.JSON(200, gin.H{
		"message": "Compra actualizada exitosamente",
	})
}

func EntregarPlaca2(c *gin.Context) {
	var compra mo.EntregaRequest

	// Decodificar el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&compra); err != nil {
		c.JSON(400, gin.H{
			"error": fmt.Sprintf("Error al leer los datos: %v", err),
		})
		return
	}

	// Buscar el registro de Placas usando el código recibido en el JSON
	var placa mo.Placas
	if err := setup.DB.Where("Codigo = ?", compra.Codigo).First(&placa).Error; err != nil {
		// Si no se encuentra el registro, devolver un error
		c.JSON(http.StatusNotFound, gin.H{"error": "Placa no encontrada"})
		return
	}

	// Buscar la veterinaria por su UID
	var Veterinaria mo.Veterinarias
	if err := setup.DB.Where("UIDVets = ? ", compra.UIDVets).First(&Veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Veterinaria no encontrada"})
		return
	}

	// Actualizar los campos de la placa
	placa.Veterinaria = Veterinaria.Nombre
	placa.FechaEntrega = time.Now() // Asignamos la fecha de entrega actual
	placa.Status = true             // Marcamos la placa como entregada
	placa.UIDTag = compra.UIDTag    // Asignamos el UID del Tag recibido en la solicitud

	// Intentamos guardar los cambios en la base de datos para la Placa
	if err := setup.DB.Save(&placa).Error; err != nil {
		c.JSON(500, gin.H{
			"error": fmt.Sprintf("Error al actualizar el registro de placa: %v", err),
		})
		return
	}

	// Buscar el inventario de la veterinaria para esa placa
	var inventario mo.Inventario
	if err := setup.DB.Where("UIDVets = ? AND Sucursal = ?", compra.UIDVets, Veterinaria.Nombre).First(&inventario).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventario no encontrado"})
		return
	}

	// Verificar si hay suficiente stock disponible
	if inventario.Stock > 0 {
		// Restar 1 de Stock y sumar 1 a Entregadas
		inventario.Stock -= 1
		inventario.Entregas += 1

		// Intentar guardar los cambios en el inventario
		if err := setup.DB.Save(&inventario).Error; err != nil {
			c.JSON(500, gin.H{
				"error": fmt.Sprintf("Error al actualizar el inventario: %v", err),
			})
			return
		}
	} else {
		// Si no hay suficiente stock, devolver un error
		c.JSON(http.StatusBadRequest, gin.H{"error": "No hay suficiente stock disponible"})
		return
	}

	// Registrar mensaje de éxito
	log.Println("Placa entregada y registro actualizado exitosamente.")

	// Devolver una respuesta exitosa
	c.JSON(200, gin.H{
		"message": "Placa entregada y registro actualizado exitosamente",
	})
}

func GetInventario(c *gin.Context) {
	var inventario []mo.Inventario

	// Consultar todos los registros en la tabla Inventario
	if err := setup.DB.Find(&inventario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
		return
	}

	// Responder con la lista de inventarios
	c.JSON(http.StatusOK, inventario)
}

func AgregarStock(c *gin.Context) {
	// Estructura para recibir el JSON con la cantidad
	var input struct {
		Stock int `json:"stock"`
	}

	// Leer el JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Buscar el registro con UIDVets = '000000' y Sucursal = 'Bodega'
	var inventario mo.Inventario
	if err := setup.DB.Where("UIDVets = ? AND Sucursal = ?", "000000", "Bodega").First(&inventario).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Registro no encontrado"})
		return
	}

	// Sumar la cantidad al stock existente
	inventario.Stock += input.Stock

	// Guardar el registro actualizado
	if err := setup.DB.Save(&inventario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el stock"})
		return
	}

	// Responder con el nuevo stock actualizado
	c.JSON(http.StatusOK, gin.H{"message": "Stock actualizado", "nuevo_stock": inventario.Stock})
}

func AgregarStockSucursal(c *gin.Context) {
	// Estructura para recibir el JSON con la cantidad, UIDVets y Sucursal
	var input struct {
		UIDVets  string `json:"UIDVets"`
		Sucursal string `json:"Sucursal"`
		Stock    int    `json:"stock"`
	}

	// Leer el JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Buscar el registro de la Sucursal con el UIDVets y Sucursal proporcionados
	var sucursal mo.Inventario
	if err := setup.DB.Where("UIDVets = ? AND Sucursal = ?", input.UIDVets, input.Sucursal).First(&sucursal).Error; err != nil {
		// Si no se encuentra el registro de la Sucursal, lo creamos con el stock proporcionado
		// Si no se encuentra el registro de la Sucursal, lo creamos con el stock proporcionado
		if err := setup.DB.Create(&mo.Inventario{
			UIDVets:  input.UIDVets,
			Sucursal: input.Sucursal,
			Stock:    input.Stock, // Aquí se asigna el stock recibido
		}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo crear el registro de la sucursal"})
			return
		}
		// Respondemos que el stock fue creado y agregado
		c.JSON(http.StatusOK, gin.H{
			"message":     "Registro de la sucursal creado y stock agregado",
			"nuevo_stock": input.Stock,
		})
		return
	}

	// Buscar el registro de la Bodega con el UIDVets '000000' y Sucursal 'Bodega'
	var bodega mo.Inventario
	if err := setup.DB.Where("UIDVets = ? AND Sucursal = ?", "000000", "Bodega").First(&bodega).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Registro de Bodega no encontrado"})
		return
	}

	// Verificar que haya suficiente stock en la Bodega para descontar
	if bodega.Stock < input.Stock {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No hay suficiente stock en la Bodega"})
		return
	}

	// Sumar el stock a la sucursal
	sucursal.Stock += input.Stock

	// Descontar el stock de la Bodega
	bodega.Stock -= input.Stock

	// Guardar los registros actualizados
	if err := setup.DB.Save(&sucursal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el stock de la sucursal"})
		return
	}

	if err := setup.DB.Save(&bodega).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el stock de la Bodega"})
		return
	}

	// Crear el movimiento de inventario de entrada
	crearMovimientoInventario(input.UIDVets, input.Sucursal, "Entrada", input.Stock)

	// Crear el movimiento de inventario de salida (descuento en la bodega)
	crearMovimientoInventario("000000", "Bodega", "Salida", input.Stock)

	// Responder con el nuevo stock actualizado
	c.JSON(http.StatusOK, gin.H{
		"message":      "Stock actualizado",
		"nuevo_stock":  sucursal.Stock,
		"stock_bodega": bodega.Stock,
	})
}

func crearMovimientoInventario(uidVets, sucursal, tipo string, cantidad int) {
	// Generar un UID único de 6 caracteres para el registro
	uidRegistro := utils.GenerarContraseña(6)

	// Obtener la fecha y hora actual
	fecha := time.Now().Format("2006-01-02")
	hora := time.Now().Format("15:04:05")

	// Crear el registro en la tabla RegistroInventario
	registro := mo.RegistroInventario{
		UIDRegistro: uidRegistro,
		UIDVets:     uidVets,
		Sucursal:    sucursal,
		Tipo:        tipo,
		Cantidad:    cantidad,
		Fecha:       fecha,
		Hora:        hora,
	}

	// Guardar el movimiento en la base de datos
	if err := setup.DB.Create(&registro).Error; err != nil {
		fmt.Printf("Error al registrar movimiento de inventario: %v\n", err)
	}
}

func AgregarDistribuidor(c *gin.Context) {
	// Estructura para recibir el JSON con la cantidad, Sucursal y Stock
	var input struct {
		Sucursal string `json:"Sucursal"`
		Stock    int    `json:"stock"`
	}

	// Leer el JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Generar un UIDVets de 6 dígitos
	UIDVets := utils.GenerarContraseña(6)

	// Generar un UIDVets único
	for verificarUIDExistente(UIDVets) {
		// Si existe, generar un nuevo UIDVets
		UIDVets = utils.GenerarContraseña(6)
	}

	// Buscar el registro de la Bodega con el UIDVets '000000' y Sucursal 'Bodega'
	var bodega mo.Inventario
	if err := setup.DB.Where("UIDVets = ? AND Sucursal = ?", "000000", "Bodega").First(&bodega).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Registro de Bodega no encontrado"})
		return
	}

	// Verificar que haya suficiente stock en la Bodega para descontar
	if bodega.Stock < input.Stock {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No hay suficiente stock en la Bodega"})
		return
	}

	// Buscar el registro de la Sucursal con el UIDVets y Sucursal proporcionados
	var sucursal mo.Inventario
	if err := setup.DB.Create(&mo.Inventario{
		UIDVets:  UIDVets,
		Sucursal: input.Sucursal,
		Stock:    input.Stock, // Asignamos el stock directamente
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo crear el registro de la sucursal"})
		return
	}

	// Sumar el stock a la sucursal
	sucursal.UIDVets = UIDVets
	sucursal.Sucursal = input.Sucursal
	sucursal.Stock += input.Stock

	// Descontar el stock de la Bodega
	bodega.Stock -= input.Stock

	// Guardar los registros actualizados
	if err := setup.DB.Save(&sucursal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el stock de la sucursal"})
		return
	}

	if err := setup.DB.Save(&bodega).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el stock de la Bodega"})
		return
	}

	// Crear el movimiento de inventario de entrada
	crearMovimientoInventario(UIDVets, input.Sucursal, "Entrada", input.Stock)

	// Crear el movimiento de inventario de salida (descuento en la bodega)
	crearMovimientoInventario("000000", "Bodega", "Salida", input.Stock)

	// Responder con el nuevo stock actualizado
	c.JSON(http.StatusOK, gin.H{
		"message":      "Stock actualizado",
		"nuevo_stock":  sucursal.Stock,
		"stock_bodega": bodega.Stock,
	})
}

func GetNumeros(c *gin.Context) {
	var datos []struct {
		Sucursal string `json:"sucursal"`
		Ventas   int    `json:"ventas"`
		Entregas int    `json:"entregas"`
	}

	// Consultar solo Ventas y Entregas, excluyendo registros con Sucursal = 'Bodega'
	if err := setup.DB.
		Table("Inventario").
		Select("Sucursal, Ventas, Entregas").
		Where("Sucursal <> ?", "Bodega").
		Find(&datos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
		return
	}

	c.JSON(http.StatusOK, datos)
}
