SET @old_http := 'http://127.0.0.1:8010';
SET @old_localhost := 'http://localhost:8010';

UPDATE global_variables
SET image_file = REPLACE(REPLACE(image_file, CONCAT(@old_http, '/media/'), ''), CONCAT(@old_localhost, '/media/'), '')
WHERE image_file LIKE CONCAT(@old_http, '/media/%')
   OR image_file LIKE CONCAT(@old_localhost, '/media/%');

UPDATE global_variables
SET value = REPLACE(REPLACE(value, @old_http, ''), @old_localhost, '')
WHERE value LIKE CONCAT('%', @old_http, '%')
   OR value LIKE CONCAT('%', @old_localhost, '%');

UPDATE generated_images
SET image_url = REPLACE(REPLACE(image_url, @old_http, ''), @old_localhost, ''),
    thumbnail_url = REPLACE(REPLACE(thumbnail_url, @old_http, ''), @old_localhost, '')
WHERE image_url LIKE CONCAT('%', @old_http, '%')
   OR image_url LIKE CONCAT('%', @old_localhost, '%')
   OR thumbnail_url LIKE CONCAT('%', @old_http, '%')
   OR thumbnail_url LIKE CONCAT('%', @old_localhost, '%');

UPDATE generated_videos
SET video_url = REPLACE(REPLACE(video_url, @old_http, ''), @old_localhost, ''),
    thumbnail_url = REPLACE(REPLACE(thumbnail_url, @old_http, ''), @old_localhost, '')
WHERE video_url LIKE CONCAT('%', @old_http, '%')
   OR video_url LIKE CONCAT('%', @old_localhost, '%')
   OR thumbnail_url LIKE CONCAT('%', @old_http, '%')
   OR thumbnail_url LIKE CONCAT('%', @old_localhost, '%');

UPDATE edited_images
SET source_image_url = REPLACE(REPLACE(source_image_url, @old_http, ''), @old_localhost, ''),
    edited_image_url = REPLACE(REPLACE(edited_image_url, @old_http, ''), @old_localhost, '')
WHERE source_image_url LIKE CONCAT('%', @old_http, '%')
   OR source_image_url LIKE CONCAT('%', @old_localhost, '%')
   OR edited_image_url LIKE CONCAT('%', @old_http, '%')
   OR edited_image_url LIKE CONCAT('%', @old_localhost, '%');

UPDATE multi_grid_image_tasks
SET source_image_url = REPLACE(REPLACE(source_image_url, @old_http, ''), @old_localhost, '')
WHERE source_image_url LIKE CONCAT('%', @old_http, '%')
   OR source_image_url LIKE CONCAT('%', @old_localhost, '%');

UPDATE multi_grid_tiles
SET tile_image_url = REPLACE(REPLACE(tile_image_url, @old_http, ''), @old_localhost, '')
WHERE tile_image_url LIKE CONCAT('%', @old_http, '%')
   OR tile_image_url LIKE CONCAT('%', @old_localhost, '%');

UPDATE project_stages
SET input_data = REPLACE(REPLACE(input_data, @old_http, ''), @old_localhost, ''),
    output_data = REPLACE(REPLACE(output_data, @old_http, ''), @old_localhost, '')
WHERE input_data LIKE CONCAT('%', @old_http, '%')
   OR input_data LIKE CONCAT('%', @old_localhost, '%')
   OR output_data LIKE CONCAT('%', @old_http, '%')
   OR output_data LIKE CONCAT('%', @old_localhost, '%');

UPDATE model_usage_logs
SET request_data = REPLACE(REPLACE(request_data, @old_http, ''), @old_localhost, ''),
    response_data = REPLACE(REPLACE(response_data, @old_http, ''), @old_localhost, '')
WHERE request_data LIKE CONCAT('%', @old_http, '%')
   OR request_data LIKE CONCAT('%', @old_localhost, '%')
   OR response_data LIKE CONCAT('%', @old_http, '%')
   OR response_data LIKE CONCAT('%', @old_localhost, '%');

UPDATE project_stages
SET input_data = REPLACE(REPLACE(input_data, @old_http, ''), @old_localhost, ''),
    output_data = REPLACE(REPLACE(output_data, @old_http, ''), @old_localhost, '')
WHERE input_data LIKE CONCAT('%', @old_http, '%')
   OR input_data LIKE CONCAT('%', @old_localhost, '%')
   OR output_data LIKE CONCAT('%', @old_http, '%')
   OR output_data LIKE CONCAT('%', @old_localhost, '%');
