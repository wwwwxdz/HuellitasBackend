package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

type postgresComentarioRepository struct {
	db *gorm.DB
}

func NewPostgresComentarioRepository(db *gorm.DB) repository.ComentarioRepository {
	return &postgresComentarioRepository{db: db}
}

func (r *postgresComentarioRepository) Create(ctx context.Context, comentario *entity.ComentarioReporte) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Crear el comentario
		if err := tx.Create(comentario).Error; err != nil {
			return err
		}

		// 2. Actualizar contador físico en el reporte basado en el conteo real
		var actualTotal int64
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", comentario.IDReporteMascota).
			Count(&actualTotal).Error; err != nil {
			return err
		}

		return tx.Model(&entity.ReporteMascota{}).
			Where("id_reporte_mascota = ?", comentario.IDReporteMascota).
			Update("total_comentarios", actualTotal).Error
	})
}

func (r *postgresComentarioRepository) FindByReporte(ctx context.Context, idReporte, idUsuario string) ([]entity.ComentarioReporte, error) {
	type comentarioSPResult struct {
		IDComentario      string    `gorm:"column:id_comentario"`
		IDReporteMascota  string    `gorm:"column:id_reporte_mascota"`
		IDUsuario         string    `gorm:"column:id_usuario"`
		IDComentarioPadre *string   `gorm:"column:id_comentario_padre"`
		Contenido         string    `gorm:"column:contenido"`
		CreadoEn          time.Time `gorm:"column:creado_en"`
		EstaEliminado     bool      `gorm:"column:esta_eliminado"`
		UNombre           string    `gorm:"column:u_nombre"`
		UFotoPerfil       string    `gorm:"column:u_foto_perfil"`
		TotalLikes        int       `gorm:"column:total_likes"`
		IsLiked           bool      `gorm:"column:is_liked"`
		Nivel             int       `gorm:"column:nivel"`
	}

	var results []comentarioSPResult
	err := r.db.WithContext(ctx).Raw("SELECT * FROM fn_obtener_comentarios_reporte(?, ?)", idReporte, nilIfEmpty(idUsuario)).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	// Mapa para organizar el árbol
	comentariosMap := make(map[string]*entity.ComentarioReporte)
	var raices []entity.ComentarioReporte

	// Primera pasada: Crear entidades y llenar mapa
	for _, res := range results {
		comentario := &entity.ComentarioReporte{
			IDComentario:      res.IDComentario,
			IDReporteMascota:  res.IDReporteMascota,
			IDUsuario:         res.IDUsuario,
			IDComentarioPadre: res.IDComentarioPadre,
			Contenido:         res.Contenido,
			CreadoEn:          res.CreadoEn,
			EstaEliminado:     res.EstaEliminado,
			TotalLikes:        res.TotalLikes,
			IsLiked:           res.IsLiked,
			Usuario: entity.Usuario{
				IDUsuario:  res.IDUsuario,
				Nombre:     res.UNombre,
				FotoPerfil: res.UFotoPerfil,
			},
			Respuestas: []entity.ComentarioReporte{},
		}
		comentariosMap[res.IDComentario] = comentario
	}

	// Segunda pasada: Construir jerarquía
	for _, res := range results {
		comentario := comentariosMap[res.IDComentario]
		if res.IDComentarioPadre == nil {
			raices = append(raices, *comentario)
		} else {
			if padre, ok := comentariosMap[*res.IDComentarioPadre]; ok {
				padre.Respuestas = append(padre.Respuestas, *comentario)
			}
		}
	}

	// Necesitamos actualizar las raíces con sus respuestas pobladas
	// (En la segunda pasada agregamos a los punteros en el mapa, pero raices tiene copias iniciales)
	finalRaices := make([]entity.ComentarioReporte, 0)
	for _, res := range results {
		if res.IDComentarioPadre == nil {
			finalRaices = append(finalRaices, *comentariosMap[res.IDComentario])
		}
	}

	return finalRaices, nil
}

func (r *postgresComentarioRepository) FindByID(ctx context.Context, idComentario string) (*entity.ComentarioReporte, error) {
	var comentario entity.ComentarioReporte
	if err := r.db.WithContext(ctx).
		Select("*, (SELECT COUNT(*) FROM like_comentarios WHERE like_comentarios.id_comentario = comentario_reportes.id_comentario) as total_likes").
		Preload("Usuario").
		First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
		return nil, err
	}
	return &comentario, nil
}

func (r *postgresComentarioRepository) IncrementarLikes(ctx context.Context, idComentario string) error {
	return r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
		Where("id_comentario = ?", idComentario).
		Update("total_likes", gorm.Expr("total_likes + ?", 1)).Error
}

func (r *postgresComentarioRepository) DecrementarLikes(ctx context.Context, idComentario string) error {
	return r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
		Where("id_comentario = ?", idComentario).
		Update("total_likes", gorm.Expr("total_likes - ?", 1)).Error
}

func (r *postgresComentarioRepository) Delete(ctx context.Context, idComentario, idUsuario string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var comentario entity.ComentarioReporte
		if err := tx.Select("id_reporte_mascota").First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
			return err
		}

		// Eliminación lógica — solo el autor puede eliminar
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_comentario = ? AND id_usuario = ?", idComentario, idUsuario).
			Update("esta_eliminado", true).Error; err != nil {
			return err
		}

		// Actualizar contador físico basado en conteo real
		var actualTotal int64
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", comentario.IDReporteMascota).
			Count(&actualTotal).Error; err != nil {
			return err
		}

		return tx.Model(&entity.ReporteMascota{}).
			Where("id_reporte_mascota = ?", comentario.IDReporteMascota).
			Update("total_comentarios", actualTotal).Error
	})
}

func (r *postgresComentarioRepository) DeleteByModerador(ctx context.Context, idComentario string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var comentario entity.ComentarioReporte
		if err := tx.Select("id_reporte_mascota").First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
			return err
		}

		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_comentario = ?", idComentario).
			Update("esta_eliminado", true).Error; err != nil {
			return err
		}

		// Actualizar contador físico basado en conteo real
		var actualTotal int64
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", comentario.IDReporteMascota).
			Count(&actualTotal).Error; err != nil {
			return err
		}

		return tx.Model(&entity.ReporteMascota{}).
			Where("id_reporte_mascota = ?", comentario.IDReporteMascota).
			Update("total_comentarios", actualTotal).Error
	})
}
