package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"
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
	var result struct {
		IDComentario  string    `gorm:"column:id_comentario"`
		CreadoEn      time.Time `gorm:"column:creado_en"`
		UsuarioNombre string    `gorm:"column:usuario_nombre"`
		UsuarioFoto   string    `gorm:"column:usuario_foto"`
	}

	imgs := make([]string, 0, len(comentario.Imagenes))
	for _, img := range comentario.Imagenes {
		imgs = append(imgs, img.URL)
	}

	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_crear_comentario(?::uuid, ?::uuid, ?::uuid, ?::text, ?::text[], ?::uuid)",
		comentario.IDReporteMascota,
		comentario.IDUsuario,
		comentario.IDComentarioPadre,
		comentario.Contenido,
		"{"+strings.Join(imgs, ",")+"}",
		comentario.IDOrganizacion,
	).Scan(&result).Error
	if err != nil {
		return err
	}

	comentario.IDComentario = result.IDComentario
	comentario.CreadoEn = result.CreadoEn
	comentario.Usuario = entity.Usuario{
		IDUsuario:  comentario.IDUsuario,
		Nombre:     result.UsuarioNombre,
		FotoPerfil: result.UsuarioFoto,
	}
	return nil
}

// buildComentarioTree construye recursivamente el árbol de comentarios y respuestas
// preservando cualquier nivel de anidamiento y el orden devuelto por el SP.
func buildComentarioTree(id string, byID map[string]*entity.ComentarioReporte, childrenByParent map[string][]string) entity.ComentarioReporte {
	node := *byID[id]
	childIDs := childrenByParent[id]
	node.Respuestas = make([]entity.ComentarioReporte, 0, len(childIDs))
	for _, childID := range childIDs {
		node.Respuestas = append(node.Respuestas, buildComentarioTree(childID, byID, childrenByParent))
	}
	return node
}

func (r *postgresComentarioRepository) FindByReporte(ctx context.Context, idReporte, idUsuario string, limit, offset int) ([]entity.ComentarioReporte, int64, error) {
	type comentarioSPResult struct {
		TotalCount        int64     `gorm:"column:total_count"`
		IDComentario      string    `gorm:"column:id_comentario"`
		IDUsuario         string    `gorm:"column:id_usuario"`
		IDComentarioPadre *string   `gorm:"column:id_comentario_padre"`
		UsuarioNombre     string    `gorm:"column:usuario_nombre"`
		UsuarioFoto       string    `gorm:"column:usuario_foto"`
		IDOrganizacion    *string   `gorm:"column:id_organizacion"`
		OrgNombre         string    `gorm:"column:org_nombre"`
		OrgSlug           string    `gorm:"column:org_slug"`
		OrgTipo           string    `gorm:"column:org_tipo"`
		OrgLogo           string    `gorm:"column:org_logo"`
		OrgVerificada     bool      `gorm:"column:org_verificada"`
		Contenido         string    `gorm:"column:contenido"`
		CreadoEn          time.Time `gorm:"column:creado_en"`
		CalcLikes         int       `gorm:"column:calc_likes"`
		LikedPorUsuario   bool      `gorm:"column:liked_por_usuario"`
	}

	activeOrgID := entity.ActiveOrganizacionIDFromContext(ctx)

	var results []comentarioSPResult
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_comentarios_reporte(?::uuid, ?::uuid, ?::int, ?::int, ?::uuid)",
		idReporte,
		nilIfEmpty(idUsuario),
		limit,
		offset,
		nilIfEmpty(activeOrgID),
	).Scan(&results).Error
	if err != nil {
		return nil, 0, err
	}

	if len(results) == 0 {
		return []entity.ComentarioReporte{}, 0, nil
	}

	totalCount := results[0].TotalCount
	byID := make(map[string]*entity.ComentarioReporte, len(results))
	childrenByParent := make(map[string][]string)
	var rootIDs []string

	for _, res := range results {
		var orgEntity *entity.Organizacion
		if res.IDOrganizacion != nil && *res.IDOrganizacion != "" {
			orgEntity = &entity.Organizacion{
				IDOrganizacion: *res.IDOrganizacion,
				Nombre:         res.OrgNombre,
				Slug:           res.OrgSlug,
				Tipo:           res.OrgTipo,
				LogoURL:        res.OrgLogo,
				Verificada:     res.OrgVerificada,
			}
		}

		byID[res.IDComentario] = &entity.ComentarioReporte{
			IDComentario:      res.IDComentario,
			IDReporteMascota:  idReporte,
			IDUsuario:         res.IDUsuario,
			IDOrganizacion:    res.IDOrganizacion,
			IDComentarioPadre: res.IDComentarioPadre,
			Contenido:         res.Contenido,
			CreadoEn:          res.CreadoEn,
			TotalLikes:        res.CalcLikes,
			IsLiked:           res.LikedPorUsuario,
			Usuario: entity.Usuario{
				IDUsuario:  res.IDUsuario,
				Nombre:     res.UsuarioNombre,
				FotoPerfil: res.UsuarioFoto,
			},
			Organizacion: orgEntity,
			Respuestas:   []entity.ComentarioReporte{},
		}

		if res.IDComentarioPadre == nil {
			rootIDs = append(rootIDs, res.IDComentario)
		} else {
			childrenByParent[*res.IDComentarioPadre] = append(childrenByParent[*res.IDComentarioPadre], res.IDComentario)
		}
	}

	raices := make([]entity.ComentarioReporte, 0, len(rootIDs))
	for _, rootID := range rootIDs {
		raices = append(raices, buildComentarioTree(rootID, byID, childrenByParent))
	}

	return raices, totalCount, nil
}

func (r *postgresComentarioRepository) FindByID(ctx context.Context, idComentario string) (*entity.ComentarioReporte, error) {
	var comentario entity.ComentarioReporte
	if err := r.db.WithContext(ctx).
		Preload("Usuario").
		Where("esta_eliminado = false").
		First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
		return nil, err
	}
	return &comentario, nil
}

func (r *postgresComentarioRepository) Delete(ctx context.Context, idReporte, idComentario, idUsuario string) error {
	var deleted bool
	err := r.db.WithContext(ctx).Raw("SELECT fn_eliminar_comentario(?, ?, ?)", idComentario, idUsuario, idReporte).Scan(&deleted).Error
	if err != nil {
		return err
	}
	if !deleted {
		return repository.ErrComentarioNoEncontrado
	}
	return nil
}

func (r *postgresComentarioRepository) DeleteByModerador(ctx context.Context, idComentario string) error {
	var deleted bool
	err := r.db.WithContext(ctx).Raw("SELECT fn_eliminar_comentario(?, NULL, NULL)", idComentario).Scan(&deleted).Error
	if err != nil {
		return err
	}
	if !deleted {
		return repository.ErrComentarioNoEncontrado
	}
	return nil
}

func (r *postgresComentarioRepository) DeleteByModeradorEnReporte(ctx context.Context, idReporte, idComentario string) error {
	var deleted bool
	err := r.db.WithContext(ctx).Raw("SELECT fn_eliminar_comentario(?, NULL, ?)", idComentario, idReporte).Scan(&deleted).Error
	if err != nil {
		return err
	}
	if !deleted {
		return repository.ErrComentarioNoEncontrado
	}
	return nil
}
